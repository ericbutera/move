// Package browser renders isolated MapLibre pages in a reusable Chromium session.
package browser

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"iter"
	"path/filepath"
	"sync"
	"time"

	"github.com/chromedp/cdproto/cdp"
	"github.com/chromedp/cdproto/log"
	"github.com/chromedp/cdproto/runtime"
	"github.com/chromedp/chromedp"
	"github.com/ericbutera/move/workers/maps/observability"
	"github.com/ericbutera/move/workers/maps/render"
	"go.opentelemetry.io/otel"
)

var ErrConsole = errors.New("snapshot browser diagnostic")

type Browser struct {
	snapshot func(context.Context, render.Request) ([]byte, error)
	close    func() error
}

type diagnostics struct {
	mu     sync.Mutex
	errors []error
}

func New(ctx context.Context, executable, url string) (*Browser, error) {
	options := append([]chromedp.ExecAllocatorOption{}, chromedp.DefaultExecAllocatorOptions[:]...)
	options = append(options, chromedp.NoSandbox, chromedp.Flag("use-gl", "angle"),
		chromedp.Flag("use-angle", "swiftshader"), chromedp.Flag("enable-unsafe-swiftshader", true))

	if executable == "" {
		pattern := "/ms-playwright/chromium_headless_shell-*/chrome-headless-shell-linux*/chrome-headless-shell"

		matches, err := filepath.Glob(pattern)
		if err != nil {
			return nil, err
		}

		if len(matches) > 0 {
			executable = matches[0]
		}
	}

	if executable != "" {
		options = append(options, chromedp.ExecPath(executable))
	}

	allocator, stop := chromedp.NewExecAllocator(ctx, options...)

	browserCtx, cancel := chromedp.NewContext(allocator)
	if err := chromedp.Do(browserCtx); err != nil {
		cancel()
		stop()

		return nil, err
	}

	return &Browser{
		snapshot: func(requestCtx context.Context, request render.Request) ([]byte, error) {
			return snapshot(requestCtx, browserCtx, url, request)
		},
		close: func() error { return closeSession(browserCtx, cancel, stop) },
	}, nil
}

func closeSession(ctx context.Context, cancel, stop context.CancelFunc) error {
	err := chromedp.Cancel(ctx)

	cancel()
	stop()

	return err
}

func (b *Browser) Close() error { return b.close() }

func (b *Browser) Render(ctx context.Context, request render.Request) ([]byte, error) {
	return b.snapshot(ctx, request)
}

func snapshot(ctx, session context.Context, url string, request render.Request) ([]byte, error) {
	tab, closeTab := chromedp.NewContext(session, chromedp.WithNewBrowserContext())
	defer closeTab()

	tab, stop := context.WithTimeout(tab, 45*time.Second)
	defer stop()

	if err := chromedp.Do(tab, chromedp.Func(func(ctx context.Context, target *chromedp.Target) error {
		_, err := cdp.Call(ctx, target, log.Enable, cdp.Empty{})

		return err
	})); err != nil {
		return nil, err
	}

	diagnostics, stopConsole := watchConsole(tab)
	defer stopConsole()

	if err := renderMap(tab, ctx, url, request); err != nil {
		return nil, err
	}

	if err := diagnostics.err(); err != nil {
		return nil, err
	}

	spanCtx, span := otel.Tracer("move-map-renderer").Start(ctx, "move.maps.screenshot")
	defer span.End()

	png, err := chromedp.Run(tab, chromedp.CaptureScreenshot())

	stopConsole()

	err = errors.Join(err, diagnostics.err())
	if err != nil {
		observability.Error(spanCtx, "Map screenshot failed", err, "screenshot")
	}

	return png, err
}

func renderMap(tab, parent context.Context, url string, request render.Request) error {
	ctx, span := otel.Tracer("move-map-renderer").Start(parent, "move.maps.browser_render")
	defer span.End()

	width, height := request.Dimensions()

	data, err := json.Marshal(request)
	if err != nil {
		return err
	}

	err = chromedp.Do(tab,
		chromedp.EmulateViewport(int64(width), int64(height), chromedp.EmulateScale(float64(request.DPR))),
		chromedp.Navigate(url))
	if err == nil {
		_, err = chromedp.Run(tab, chromedp.Poll[bool](`typeof window.renderMap === "function"`))
	}

	if err == nil {
		expression := "window.renderMap(" + string(data) + ")"
		_, err = chromedp.Run(tab, chromedp.Evaluate[bool](expression, func(p *runtime.EvaluateParams) {
			p.AwaitPromise = new(true)
		}))
	}

	if err != nil {
		observability.Error(ctx, "Map browser rendering failed", err, "browser_render")
	}

	return err
}

func watchConsole(ctx context.Context) (*diagnostics, func()) {
	ctx, cancel := context.WithCancel(ctx)
	messages := chromedp.Console(ctx)
	diagnostics := &diagnostics{}

	done := make(chan struct{})
	go func() { defer close(done); diagnostics.collect(messages) }()

	return diagnostics, func() { cancel(); <-done }
}

func (d *diagnostics) collect(messages iter.Seq2[chromedp.ConsoleMessage, error]) {
	for message, err := range messages {
		if errors.Is(err, context.Canceled) {
			return
		}

		if message.Type == chromedp.ConsoleWarning || message.Type == chromedp.ConsoleError || message.IsException() {
			err = fmt.Errorf("%w: %s", ErrConsole, message.String())
		}

		if err != nil {
			d.mu.Lock()
			d.errors = append(d.errors, err)
			d.mu.Unlock()
		}
	}
}

func (d *diagnostics) err() error {
	d.mu.Lock()
	defer d.mu.Unlock()

	return errors.Join(d.errors...)
}
