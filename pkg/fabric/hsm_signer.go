//go:build hsm

package fabric

import (
	"crypto/sha256"
	"fmt"
	"strings"

	"github.com/miekg/pkcs11"
)

type hsmSigner struct {
	ctx       *pkcs11.Ctx
	session   pkcs11.SessionHandle
	privateKey pkcs11.ObjectHandle
}

func newHSMSigner(cfg HSMConfig) (func([]byte) ([]byte, error), func() error, error) {
	if err := cfg.Validate(); err != nil {
		return nil, nil, err
	}

	ctx := pkcs11.New(cfg.LibraryPath)
	if ctx == nil {
		return nil, nil, fmt.Errorf("failed to load pkcs11 library: %s", cfg.LibraryPath)
	}
	if err := ctx.Initialize(); err != nil {
		return nil, nil, fmt.Errorf("failed to initialize pkcs11: %w", err)
	}

	session, err := openHSMSession(ctx, cfg)
	if err != nil {
		_ = ctx.Finalize()
		return nil, nil, err
	}

	privateKey, err := findHSMPrivateKey(ctx, session, cfg.KeyLabel)
	if err != nil {
		_ = ctx.Logout(session)
		_ = ctx.CloseSession(session)
		_ = ctx.Finalize()
		return nil, nil, fmt.Errorf("failed to find HSM private key: %w", err)
	}

	s := &hsmSigner{ctx: ctx, session: session, privateKey: privateKey}
	cleanup := func() error {
		if err := ctx.Logout(session); err != nil {
			return fmt.Errorf("failed to logout pkcs11 session: %w", err)
		}
		if err := ctx.CloseSession(session); err != nil {
			return fmt.Errorf("failed to close pkcs11 session: %w", err)
		}
		if err := ctx.Finalize(); err != nil {
			return fmt.Errorf("failed to finalize pkcs11: %w", err)
		}
		return nil
	}

	return s.sign, cleanup, nil
}

func openHSMSession(ctx *pkcs11.Ctx, cfg HSMConfig) (pkcs11.SessionHandle, error) {
	slots, err := ctx.GetSlotList(true)
	if err != nil {
		return 0, fmt.Errorf("failed to list pkcs11 slots: %w", err)
	}

	for _, slot := range slots {
		info, err := ctx.GetTokenInfo(slot)
		if err != nil {
			continue
		}
		if strings.TrimSpace(info.Label) != strings.TrimSpace(cfg.TokenLabel) {
			continue
		}

		session, err := ctx.OpenSession(slot, pkcs11.CKF_SERIAL_SESSION|pkcs11.CKF_RW_SESSION)
		if err != nil {
			return 0, fmt.Errorf("failed to open pkcs11 session: %w", err)
		}
		if err := ctx.Login(session, pkcs11.CKU_USER, cfg.Pin); err != nil {
			_ = ctx.CloseSession(session)
			return 0, fmt.Errorf("failed to login to pkcs11 token: %w", err)
		}
		return session, nil
	}

	return 0, fmt.Errorf("pkcs11 token not found: %s", cfg.TokenLabel)
}

func findHSMPrivateKey(ctx *pkcs11.Ctx, session pkcs11.SessionHandle, label string) (pkcs11.ObjectHandle, error) {
	template := []*pkcs11.Attribute{
		pkcs11.NewAttribute(pkcs11.CKA_CLASS, pkcs11.CKO_PRIVATE_KEY),
		pkcs11.NewAttribute(pkcs11.CKA_LABEL, label),
	}
	if err := ctx.FindObjectsInit(session, template); err != nil {
		return 0, err
	}
	defer func() { _ = ctx.FindObjectsFinal(session) }()

	objs, _, err := ctx.FindObjects(session, 1)
	if err != nil {
		return 0, err
	}
	if len(objs) == 0 {
		return 0, fmt.Errorf("private key not found with label %s", label)
	}
	return objs[0], nil
}

func (s *hsmSigner) sign(message []byte) ([]byte, error) {
	hash := sha256.Sum256(message)
	mech := []*pkcs11.Mechanism{pkcs11.NewMechanism(pkcs11.CKM_ECDSA, nil)}

	if err := s.ctx.SignInit(s.session, mech, s.privateKey); err != nil {
		return nil, fmt.Errorf("pkcs11 sign init: %w", err)
	}

	sig, err := s.ctx.Sign(s.session, hash[:])
	if err != nil {
		return nil, fmt.Errorf("pkcs11 sign: %w", err)
	}

	return sig, nil
}
