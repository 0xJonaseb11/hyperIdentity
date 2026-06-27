package gateway

import (
	"errors"
	"testing"

	gatewayproto "github.com/hyperledger/fabric-protos-go-apiv2/gateway"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc/codes"
	grpcstatus "google.golang.org/grpc/status"
)

func TestFormatFabricErrorIncludesEndorsementDetails(t *testing.T) {
	t.Parallel()

	st, err := grpcstatus.New(codes.Aborted, "failed to collect enough transaction endorsements").WithDetails(
		&gatewayproto.ErrorDetail{
			Address: "peer0.org1.example.com:7051",
			MspId:   "Org1MSP",
			Message: "chaincode response 500, validation failed",
		},
	)
	require.NoError(t, err)

	formatted := formatFabricError("submit IssueIdentity", st.Err())
	assert.Contains(t, formatted.Error(), "endorsement details:")
	assert.Contains(t, formatted.Error(), "peer0.org1.example.com:7051")
	assert.Contains(t, formatted.Error(), "validation failed")
}

func TestFormatFabricErrorWithoutDetails(t *testing.T) {
	t.Parallel()

	formatted := formatFabricError("submit IssueIdentity", errors.New("connection refused"))
	assert.Equal(t, "submit IssueIdentity: connection refused", formatted.Error())
}
