package gateway

import (
	"context"

	consumer "github.com/ericbutera/move/internal/integrations/stravagateway"
	"github.com/ericbutera/move/internal/storage/ent"
	"github.com/ericbutera/move/internal/storage/ent/gatewayconnection"
	"github.com/ericbutera/move/internal/storage/ent/user"
)

func (repository *Repository) binding(ctx context.Context, delivery consumer.Delivery) error {
	binding := delivery.Message.GetBinding()

	row, err := repository.client.GatewayConnection.Query().Where(
		gatewayconnection.AppIDEQ(binding.GetAppId()),
		gatewayconnection.HasOwnerWith(user.PidEQ(delivery.OwnerID), user.DisabledEQ(false)),
	).Only(ctx)
	if ent.IsNotFound(err) {
		return consumer.ErrForbidden
	}

	if err != nil {
		return err
	}

	if !row.Enabled || row.LinkID != delivery.LinkID || row.ConnectionID != delivery.ConnectionID ||
		row.AthleteID != binding.GetAthleteId() || row.Generation != binding.GetConnectionGeneration() {
		return consumer.ErrBinding
	}

	return nil
}

func (repository *Repository) Ready(ctx context.Context) error {
	_, receiptErr := repository.client.GatewayReceipt.Query().Limit(1).IDs(ctx)
	if receiptErr != nil {
		return receiptErr
	}

	_, bindingErr := repository.client.GatewayConnection.Query().Limit(1).IDs(ctx)

	return bindingErr
}

var _ consumer.ReceiptRepository = (*Repository)(nil)
