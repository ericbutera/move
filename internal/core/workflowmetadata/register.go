package workflowmetadata

import (
	"context"
	"errors"
	"fmt"

	"go.temporal.io/api/enums/v1"
	"go.temporal.io/api/operatorservice/v1"
)

var ErrAttributeType = errors.New("must be a Keyword search attribute")

// Register creates only missing attributes; an incompatible existing definition is an error.
func Register(ctx context.Context, connection operatorservice.OperatorServiceClient, namespace string) error {
	attributes, err := connection.ListSearchAttributes(ctx, &operatorservice.ListSearchAttributesRequest{Namespace: namespace})
	if err != nil {
		return err
	}

	missing := map[string]enums.IndexedValueType{}

	for _, name := range []string{"MoveUserId", "MoveProvider"} {
		value, exists := attributes.GetCustomAttributes()[name]
		if exists && value != enums.INDEXED_VALUE_TYPE_KEYWORD {
			return fmt.Errorf("%s %w", name, ErrAttributeType)
		}

		if !exists {
			missing[name] = enums.INDEXED_VALUE_TYPE_KEYWORD
		}
	}

	if len(missing) == 0 {
		return nil
	}

	_, err = connection.AddSearchAttributes(ctx, &operatorservice.AddSearchAttributesRequest{Namespace: namespace, SearchAttributes: missing})

	return err
}
