package gateway

import (
	"fmt"
	"strings"

	gatewayproto "github.com/hyperledger/fabric-protos-go-apiv2/gateway"
	"google.golang.org/grpc/status"
)

func formatFabricError(action string, err error) error {
	if err == nil {
		return nil
	}

	st, ok := status.FromError(err)
	if !ok {
		return fmt.Errorf("%s: %w", action, err)
	}

	details := endorsementDetails(st.Details())
	if len(details) == 0 {
		return fmt.Errorf("%s: %w", action, err)
	}

	return fmt.Errorf("%s: %w; endorsement details: %s", action, err, strings.Join(details, "; "))
}

func endorsementDetails(details []any) []string {
	out := make([]string, 0, len(details))
	for _, detail := range details {
		ed, ok := detail.(*gatewayproto.ErrorDetail)
		if !ok {
			continue
		}
		out = append(out, fmt.Sprintf("%s (%s): %s", ed.GetAddress(), ed.GetMspId(), ed.GetMessage()))
	}
	return out
}
