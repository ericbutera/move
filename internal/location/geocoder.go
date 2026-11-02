// Package location resolves nearby city labels offline using Bike's GeoNames snapshot.
package location

import (
	"bytes"
	"compress/gzip"
	"context"
	_ "embed"
	"encoding/csv"
	"errors"
	"io"
	"math"
	"strconv"
	"strings"
	"sync"

	"github.com/kyroy/kdtree"
)

const Provenance = "geonames/reverse_geocoder-4.1.1"

var ErrDataset = errors.New("invalid embedded city dataset")

//go:embed data/cities.csv.gz
var cities []byte

type place struct {
	coordinates [3]float64
	name        string
}

func (point *place) Dimensions() int             { return len(point.coordinates) }
func (point *place) Dimension(index int) float64 { return point.coordinates[index] }

// Geocoder initializes one read-only spherical k-d tree per worker, with no network dependency.
type Geocoder struct {
	once sync.Once
	tree *kdtree.KDTree
	err  error
}

func NewGeocoder() *Geocoder { return &Geocoder{} }

func (geocoder *Geocoder) Reverse(ctx context.Context, latitude, longitude float64) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	if math.IsNaN(latitude) || math.IsNaN(longitude) || math.Abs(latitude) > 90 || math.Abs(longitude) > 180 {
		return "", nil
	}

	geocoder.once.Do(func() { geocoder.tree, geocoder.err = load() })

	if geocoder.err != nil {
		return "", geocoder.err
	}

	nearest := geocoder.tree.KNN(&place{coordinates: sphere(latitude, longitude)}, 1)
	if len(nearest) == 0 {
		return "", ErrDataset
	}

	point, ok := nearest[0].(*place)
	if !ok {
		return "", ErrDataset
	}

	return point.name, nil
}

func load() (*kdtree.KDTree, error) {
	compressed, err := gzip.NewReader(bytes.NewReader(cities))
	if err != nil {
		return nil, err
	}
	defer compressed.Close()

	reader := csv.NewReader(compressed)

	reader.FieldsPerRecord = 6
	if _, err := reader.Read(); err != nil {
		return nil, err
	}

	var points []kdtree.Point

	for {
		record, err := reader.Read()
		if errors.Is(err, io.EOF) {
			break
		}

		if err != nil {
			return nil, err
		}

		lat, latErr := strconv.ParseFloat(record[0], 64)

		lon, lonErr := strconv.ParseFloat(record[1], 64)
		if err := errors.Join(latErr, lonErr); err != nil {
			return nil, err
		}

		name := format(record[2], record[3], record[5])
		if name != "" {
			points = append(points, &place{coordinates: sphere(lat, lon), name: name})
		}
	}

	if len(points) == 0 {
		return nil, ErrDataset
	}

	return kdtree.New(points), nil
}

// sphere matches reverse_geocoder 4.1.1's nearest-neighbour metric, including longitude wraparound.
func sphere(latitude, longitude float64) [3]float64 {
	lat, lon := latitude*math.Pi/180, longitude*math.Pi/180

	return [3]float64{math.Cos(lat) * math.Cos(lon), math.Cos(lat) * math.Sin(lon), math.Sin(lat)}
}

func format(name, admin, country string) string {
	name, admin, country = strings.TrimSpace(name), strings.TrimSpace(admin), strings.TrimSpace(country)
	if name == "" {
		return ""
	}

	if admin != "" && !strings.EqualFold(name, admin) {
		return name + ", " + admin
	}

	if country != "" && !strings.EqualFold(name, country) {
		return name + ", " + country
	}

	return name
}
