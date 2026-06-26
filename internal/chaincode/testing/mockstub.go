package chaincodetest

import (
	"fmt"
	"sort"
	"strings"

	"github.com/hyperledger/fabric-chaincode-go/v2/shim"
	"github.com/hyperledger/fabric-contract-api-go/v2/contractapi"
	"github.com/hyperledger/fabric-protos-go-apiv2/ledger/queryresult"
	"github.com/hyperledger/fabric-protos-go-apiv2/peer"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type MockStub struct {
	name             string
	state            map[string][]byte
	validationParams map[string][]byte
	privateData      map[string]map[string][]byte
	events           map[string][]byte
	txID             string
}

func NewMockStub(name string) *MockStub {
	return &MockStub{
		name:             name,
		state:            make(map[string][]byte),
		validationParams: make(map[string][]byte),
		privateData:      make(map[string]map[string][]byte),
		events:           make(map[string][]byte),
		txID:             "mock-tx-1",
	}
}

func (s *MockStub) NewContext() contractapi.TransactionContextInterface {
	ctx := new(contractapi.TransactionContext)
	ctx.SetStub(s)
	return ctx
}

func (s *MockStub) GetTxID() string { return s.txID }

func (s *MockStub) GetChannelID() string { return "hyperidentity-channel" }

func (s *MockStub) GetArgs() [][]byte { return nil }

func (s *MockStub) GetStringArgs() []string { return nil }

func (s *MockStub) GetFunctionAndParameters() (string, []string) { return "", nil }

func (s *MockStub) GetArgsSlice() ([]byte, error) { return nil, nil }

func (s *MockStub) GetState(key string) ([]byte, error) {
	val, ok := s.state[key]
	if !ok {
		return nil, nil
	}
	return val, nil
}

func (s *MockStub) PutState(key string, value []byte) error {
	s.state[key] = value
	return nil
}

func (s *MockStub) DelState(key string) error {
	delete(s.state, key)
	return nil
}

func (s *MockStub) GetPrivateData(collection, key string) ([]byte, error) {
	col, ok := s.privateData[collection]
	if !ok {
		return nil, nil
	}
	val, ok := col[key]
	if !ok {
		return nil, nil
	}
	return val, nil
}

func (s *MockStub) PutPrivateData(collection, key string, value []byte) error {
	if _, ok := s.privateData[collection]; !ok {
		s.privateData[collection] = make(map[string][]byte)
	}
	s.privateData[collection][key] = value
	return nil
}

func (s *MockStub) DelPrivateData(collection, key string) error {
	if col, ok := s.privateData[collection]; ok {
		delete(col, key)
	}
	return nil
}

func (s *MockStub) SetEvent(name string, payload []byte) error {
	s.events[name] = payload
	return nil
}

func (s *MockStub) CreateCompositeKey(objectType string, attributes []string) (string, error) {
	return shim.CreateCompositeKey(objectType, attributes)
}

func (s *MockStub) SplitCompositeKey(compositeKey string) (string, []string, error) {
	return splitCompositeKeyLocal(compositeKey)
}

func splitCompositeKeyLocal(compositeKey string) (string, []string, error) {
	componentIndex := 1
	components := make([]string, 0)
	for i := 1; i < len(compositeKey); i++ {
		if compositeKey[i] == 0 {
			components = append(components, compositeKey[componentIndex:i])
			componentIndex = i + 1
		}
	}
	if len(components) == 0 {
		return "", nil, fmt.Errorf("invalid composite key")
	}
	return components[0], components[1:], nil
}

func (s *MockStub) GetStateByPartialCompositeKey(objectType string, attributes []string) (shim.StateQueryIteratorInterface, error) {
	prefix, err := shim.CreateCompositeKey(objectType, attributes)
	if err != nil {
		return nil, err
	}

	var matches []string
	for key := range s.state {
		if strings.HasPrefix(key, prefix) {
			matches = append(matches, key)
		}
	}
	sort.Strings(matches)

	return &mockStateIterator{keys: matches, stub: s}, nil
}

type mockStateIterator struct {
	keys []string
	idx  int
	stub *MockStub
}

func (it *mockStateIterator) HasNext() bool {
	return it.idx < len(it.keys)
}

func (it *mockStateIterator) Next() (*queryresult.KV, error) {
	if !it.HasNext() {
		return nil, fmt.Errorf("iterator exhausted")
	}
	key := it.keys[it.idx]
	it.idx++
	value, err := it.stub.GetState(key)
	if err != nil {
		return nil, err
	}
	return &queryresult.KV{Key: key, Value: value}, nil
}

func (it *mockStateIterator) Close() error {
	return nil
}

func (s *MockStub) GetStateByRange(_, _ string) (shim.StateQueryIteratorInterface, error) {
	return nil, fmt.Errorf("not implemented")
}

func (s *MockStub) GetStateByRangeWithPagination(_, _ string, _ int32, _ string) (shim.StateQueryIteratorInterface, *peer.QueryResponseMetadata, error) {
	return nil, nil, fmt.Errorf("not implemented")
}

func (s *MockStub) GetStateByPartialCompositeKeyWithPagination(string, []string, int32, string) (shim.StateQueryIteratorInterface, *peer.QueryResponseMetadata, error) {
	return nil, nil, fmt.Errorf("not implemented")
}

func (s *MockStub) GetQueryResult(string) (shim.StateQueryIteratorInterface, error) {
	return nil, fmt.Errorf("not implemented")
}

func (s *MockStub) GetQueryResultWithPagination(string, int32, string) (shim.StateQueryIteratorInterface, *peer.QueryResponseMetadata, error) {
	return nil, nil, fmt.Errorf("not implemented")
}

func (s *MockStub) GetHistoryForKey(string) (shim.HistoryQueryIteratorInterface, error) {
	return nil, fmt.Errorf("not implemented")
}

func (s *MockStub) GetPrivateDataHash(string, string) ([]byte, error) {
	return nil, fmt.Errorf("not implemented")
}

func (s *MockStub) PurgePrivateData(collection, key string) error {
	return s.DelPrivateData(collection, key)
}

func (s *MockStub) GetPrivateDataByRange(string, string, string) (shim.StateQueryIteratorInterface, error) {
	return nil, fmt.Errorf("not implemented")
}

func (s *MockStub) GetPrivateDataByPartialCompositeKey(string, string, []string) (shim.StateQueryIteratorInterface, error) {
	return nil, fmt.Errorf("not implemented")
}

func (s *MockStub) GetPrivateDataQueryResult(string, string) (shim.StateQueryIteratorInterface, error) {
	return nil, fmt.Errorf("not implemented")
}

func (s *MockStub) InvokeChaincode(string, [][]byte, string) *peer.Response {
	return &peer.Response{Status: shim.ERROR, Message: "not implemented"}
}

func (s *MockStub) GetStateValidationParameter(key string) ([]byte, error) {
	val, ok := s.validationParams[key]
	if !ok {
		return nil, nil
	}
	return val, nil
}

func (s *MockStub) SetStateValidationParameter(key string, value []byte) error {
	s.validationParams[key] = value
	return nil
}

func (s *MockStub) GetPrivateDataValidationParameter(string, string) ([]byte, error) {
	return nil, fmt.Errorf("not implemented")
}

func (s *MockStub) SetPrivateDataValidationParameter(string, string, []byte) error {
	return fmt.Errorf("not implemented")
}

func (s *MockStub) GetCreator() ([]byte, error) {
	return nil, fmt.Errorf("not implemented")
}

func (s *MockStub) GetTransient() (map[string][]byte, error) {
	return nil, nil
}

func (s *MockStub) GetBinding() ([]byte, error) {
	return nil, fmt.Errorf("not implemented")
}

func (s *MockStub) GetDecorations() map[string][]byte { return nil }

func (s *MockStub) GetSignedProposal() (*peer.SignedProposal, error) {
	return nil, fmt.Errorf("not implemented")
}

func (s *MockStub) GetTxTimestamp() (*timestamppb.Timestamp, error) {
	return nil, fmt.Errorf("not implemented")
}

func (s *MockStub) Event(name string) ([]byte, bool) {
	val, ok := s.events[name]
	return val, ok
}

var _ shim.ChaincodeStubInterface = (*MockStub)(nil)
