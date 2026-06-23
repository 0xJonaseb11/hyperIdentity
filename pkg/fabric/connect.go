package fabric

import (
	"crypto/x509"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/hyperledger/fabric-gateway/pkg/client"
	"github.com/hyperledger/fabric-gateway/pkg/identity"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"
)

type ConnectConfig struct {
	MSPID        string
	CertPath     string
	KeyPath      string
	TLSCertPath  string
	PeerEndpoint string
	GatewayPeer  string
	Timeouts     TimeoutConfig
}

type TimeoutConfig struct {
	Evaluate     time.Duration
	Endorse      time.Duration
	Submit       time.Duration
	CommitStatus time.Duration
}

func DefaultTimeouts() TimeoutConfig {
	return TimeoutConfig{
		Evaluate:     5 * time.Second,
		Endorse:      15 * time.Second,
		Submit:       5 * time.Second,
		CommitStatus: time.Minute,
	}
}

func Connect(cfg ConnectConfig) (*client.Gateway, error) {
	if cfg.Timeouts == (TimeoutConfig{}) {
		cfg.Timeouts = DefaultTimeouts()
	}

	conn, err := newGRPCConnection(cfg.TLSCertPath, cfg.PeerEndpoint, cfg.GatewayPeer)
	if err != nil {
		return nil, fmt.Errorf("failed to create grpc connection: %w", err)
	}

	id, signer, err := newIdentity(cfg.CertPath, cfg.KeyPath, cfg.MSPID)
	if err != nil {
		_ = conn.Close()
		return nil, fmt.Errorf("failed to create identity: %w", err)
	}

	gw, err := client.Connect(
		id,
		client.WithSign(signer),
		client.WithClientConnection(conn),
		client.WithEvaluateTimeout(cfg.Timeouts.Evaluate),
		client.WithEndorseTimeout(cfg.Timeouts.Endorse),
		client.WithSubmitTimeout(cfg.Timeouts.Submit),
		client.WithCommitStatusTimeout(cfg.Timeouts.CommitStatus),
	)
	if err != nil {
		_ = conn.Close()
		return nil, fmt.Errorf("failed to connect gateway: %w", err)
	}

	return gw, nil
}

func newGRPCConnection(tlsCertPath, peerEndpoint, gatewayPeer string) (*grpc.ClientConn, error) {
	certPEM, err := readFile(tlsCertPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read tls cert: %w", err)
	}

	pool := x509.NewCertPool()
	if !pool.AppendCertsFromPEM(certPEM) {
		return nil, fmt.Errorf("failed to parse tls cert")
	}

	transportCreds := credentials.NewClientTLSFromCert(pool, gatewayPeer)
	conn, err := grpc.NewClient(peerEndpoint, grpc.WithTransportCredentials(transportCreds))
	if err != nil {
		return nil, fmt.Errorf("failed to dial peer: %w", err)
	}

	return conn, nil
}

func newIdentity(certPath, keyPath, mspID string) (identity.Identity, identity.Sign, error) {
	certPEM, err := readFile(certPath)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to read cert: %w", err)
	}

	cert, err := identity.CertificateFromPEM(certPEM)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to parse cert: %w", err)
	}

	id, err := identity.NewX509Identity(mspID, cert)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to create x509 identity: %w", err)
	}

	privateKeyPEM, err := readPrivateKeyPEM(keyPath)
	if err != nil {
		return nil, nil, err
	}

	privateKey, err := identity.PrivateKeyFromPEM(privateKeyPEM)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to parse private key: %w", err)
	}

	signer, err := identity.NewPrivateKeySign(privateKey)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to create signer: %w", err)
	}

	return id, signer, nil
}

func readPrivateKeyPEM(keyPath string) ([]byte, error) {
	info, err := os.Stat(keyPath)
	if err != nil {
		return nil, fmt.Errorf("failed to stat key path: %w", err)
	}

	if !info.IsDir() {
		return readFile(keyPath)
	}

	entries, err := os.ReadDir(keyPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read keystore dir: %w", err)
	}

	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		return readFile(filepath.Join(keyPath, entry.Name()))
	}

	return nil, fmt.Errorf("no private key found in %s", keyPath)
}

func readFile(path string) ([]byte, error) {
	clean := filepath.Clean(path)
	if strings.Contains(clean, "..") {
		return nil, fmt.Errorf("invalid file path: %s", path)
	}

	data, err := os.ReadFile(clean)
	if err != nil {
		return nil, fmt.Errorf("failed to read file %s: %w", path, err)
	}
	return data, nil
}
