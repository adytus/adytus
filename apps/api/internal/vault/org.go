package vault

import (
	"encoding/json"
	"fmt"

	"github.com/google/uuid"

	"github.com/reaganiwadha/adytus/apps/api/internal/crypto"
)

func orgKeyAAD(orgID uuid.UUID, version int) []byte {
	return []byte(fmt.Sprintf("org:%s:key:v%d", orgID, version))
}

func orgPolicyAAD(orgID uuid.UUID) []byte {
	return []byte("org:" + orgID.String() + ":policy")
}

func oidcSecretAAD(orgID uuid.UUID) []byte {
	return []byte("org:" + orgID.String() + ":oidc-secret")
}

func templateDEKAAD(id uuid.UUID) []byte {
	return []byte("tpl:" + id.String() + ":dek")
}

func templateBodyAAD(id uuid.UUID) []byte {
	return []byte("tpl:" + id.String())
}

// NewOrgKey generates a random 32-byte organization key and wraps it with SERVER_KEY.
func NewOrgKey(serverKey []byte, orgID uuid.UUID, version int) (orgKey, wrapped []byte, err error) {
	orgKey, err = crypto.NewKey()
	if err != nil {
		return nil, nil, err
	}
	wrapped, err = crypto.Seal(serverKey, orgKey, orgKeyAAD(orgID, version))
	if err != nil {
		crypto.Zero(orgKey)
		return nil, nil, err
	}
	return orgKey, wrapped, nil
}

// OpenOrgKey unwraps an organization's key using SERVER_KEY.
func OpenOrgKey(serverKey []byte, orgID uuid.UUID, version int, wrapped []byte) ([]byte, error) {
	return crypto.Open(serverKey, wrapped, orgKeyAAD(orgID, version))
}

// SealOrgPolicy encrypts an org-wide policy string with the org key.
func SealOrgPolicy(orgKey []byte, orgID uuid.UUID, policy string) ([]byte, error) {
	if policy == "" {
		return nil, nil
	}
	return crypto.Seal(orgKey, []byte(policy), orgPolicyAAD(orgID))
}

// OpenOrgPolicy decrypts an org-wide policy string with the org key.
func OpenOrgPolicy(orgKey []byte, orgID uuid.UUID, ct []byte) (string, error) {
	if len(ct) == 0 {
		return "", nil
	}
	raw, err := crypto.Open(orgKey, ct, orgPolicyAAD(orgID))
	if err != nil {
		return "", err
	}
	return string(raw), nil
}

// SealOIDCSecret seals an org's OIDC client secret with SERVER_KEY.
func SealOIDCSecret(serverKey []byte, orgID uuid.UUID, secret string) ([]byte, error) {
	if secret == "" {
		return nil, nil
	}
	return crypto.Seal(serverKey, []byte(secret), oidcSecretAAD(orgID))
}

// OpenOIDCSecret unseals an org's OIDC client secret with SERVER_KEY.
func OpenOIDCSecret(serverKey []byte, orgID uuid.UUID, sealed []byte) (string, error) {
	if len(sealed) == 0 {
		return "", nil
	}
	raw, err := crypto.Open(serverKey, sealed, oidcSecretAAD(orgID))
	if err != nil {
		return "", err
	}
	return string(raw), nil
}

// SealTemplate creates a fresh per-template DEK, wraps it with parentKey (user MK or orgKey),
// and encrypts the JSON-encoded template payload.
func SealTemplate(parentKey []byte, id uuid.UUID, body any) (wrappedDEK, ct []byte, err error) {
	dek, err := crypto.NewKey()
	if err != nil {
		return nil, nil, err
	}
	defer crypto.Zero(dek)
	wrappedDEK, err = crypto.Seal(parentKey, dek, templateDEKAAD(id))
	if err != nil {
		return nil, nil, err
	}
	raw, err := json.Marshal(body)
	if err != nil {
		return nil, nil, err
	}
	ct, err = crypto.Seal(dek, raw, templateBodyAAD(id))
	if err != nil {
		return nil, nil, err
	}
	return wrappedDEK, ct, nil
}

// OpenTemplate unwraps a template's DEK with parentKey and decodes its body into dst.
func OpenTemplate(parentKey []byte, id uuid.UUID, wrappedDEK, ct []byte, dst any) error {
	dek, err := crypto.Open(parentKey, wrappedDEK, templateDEKAAD(id))
	if err != nil {
		return err
	}
	defer crypto.Zero(dek)
	raw, err := crypto.Open(dek, ct, templateBodyAAD(id))
	if err != nil {
		return err
	}
	return json.Unmarshal(raw, dst)
}
