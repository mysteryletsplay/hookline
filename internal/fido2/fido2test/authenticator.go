// Package fido2test simulates a FIDO2 authenticator and the browser around
// it, so that the WebAuthn ceremonies can be tested without hardware. It
// is only meant to be imported by tests.
package fido2test

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"fmt"

	"github.com/fxamacker/cbor/v2"
)

// Authenticator flags.
const (
	flagUserPresent  = 0x01
	flagUserVerified = 0x04
	flagAttestedData = 0x40
)

// Key is a simulated security key holding one credential.
type Key struct {
	// RPID and Origin are what the "browser" reports. Change them to
	// simulate a key used on another site.
	RPID   string
	Origin string
	// SignCount is the signature counter. It is increased before every
	// assertion; set it back to simulate a cloned key.
	SignCount uint32
	// UserVerified sets the UV flag, as after a PIN or fingerprint.
	UserVerified bool

	private      *ecdsa.PrivateKey
	credentialID []byte
}

// NewKey returns a key for the given relying party and origin.
func NewKey(rpID, origin string) *Key {
	private, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		panic(err)
	}
	id := make([]byte, 32)
	if _, err := rand.Read(id); err != nil {
		panic(err)
	}
	return &Key{RPID: rpID, Origin: origin, private: private, credentialID: id}
}

// CredentialID returns the base64url id of the key's credential.
func (k *Key) CredentialID() string {
	return base64.RawURLEncoding.EncodeToString(k.credentialID)
}

// challengeOf extracts publicKey.challenge from the options a server
// answers with.
func challengeOf(options interface{}) (string, error) {
	raw, err := json.Marshal(options)
	if err != nil {
		return "", err
	}
	parsed := struct {
		PublicKey struct {
			Challenge string `json:"challenge"`
		} `json:"publicKey"`
	}{}
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return "", err
	}
	if parsed.PublicKey.Challenge == "" {
		return "", fmt.Errorf("options carry no challenge: %s", raw)
	}
	return parsed.PublicKey.Challenge, nil
}

func (k *Key) clientData(kind, challenge string) []byte {
	data, _ := json.Marshal(map[string]interface{}{
		"type":        kind,
		"challenge":   challenge,
		"origin":      k.Origin,
		"crossOrigin": false,
	})
	return data
}

func (k *Key) authenticatorData(flags byte, attested []byte) []byte {
	rpHash := sha256.Sum256([]byte(k.RPID))
	if k.UserVerified {
		flags |= flagUserVerified
	}
	data := append([]byte{}, rpHash[:]...)
	data = append(data, flags)
	counter := make([]byte, 4)
	binary.BigEndian.PutUint32(counter, k.SignCount)
	data = append(data, counter...)
	return append(data, attested...)
}

// Create answers the options of a registration (navigator.credentials
// .create) and returns the credential as the browser would send it.
func (k *Key) Create(options interface{}) ([]byte, error) {
	challenge, err := challengeOf(options)
	if err != nil {
		return nil, err
	}
	mode, err := cbor.CTAP2EncOptions().EncMode()
	if err != nil {
		return nil, err
	}
	pad := func(b []byte) []byte {
		out := make([]byte, 32)
		copy(out[32-len(b):], b)
		return out
	}
	// COSE_Key: EC2, ES256, P-256.
	publicKey, err := mode.Marshal(map[int]interface{}{
		1: 2, 3: -7, -1: 1,
		-2: pad(k.private.X.Bytes()),
		-3: pad(k.private.Y.Bytes()),
	})
	if err != nil {
		return nil, err
	}
	attested := make([]byte, 16) // AAGUID: all zero
	length := make([]byte, 2)
	binary.BigEndian.PutUint16(length, uint16(len(k.credentialID)))
	attested = append(attested, length...)
	attested = append(attested, k.credentialID...)
	attested = append(attested, publicKey...)
	object, err := mode.Marshal(map[string]interface{}{
		"fmt":      "none",
		"attStmt":  map[string]interface{}{},
		"authData": k.authenticatorData(flagUserPresent|flagAttestedData, attested),
	})
	if err != nil {
		return nil, err
	}
	b64 := base64.RawURLEncoding.EncodeToString
	return json.Marshal(map[string]interface{}{
		"id":    k.CredentialID(),
		"rawId": k.CredentialID(),
		"type":  "public-key",
		"response": map[string]interface{}{
			"clientDataJSON":    b64(k.clientData("webauthn.create", challenge)),
			"attestationObject": b64(object),
			"transports":        []string{"usb"},
		},
		"clientExtensionResults": map[string]interface{}{},
	})
}

// Get answers the options of a login (navigator.credentials.get) and
// returns the assertion as the browser would send it.
func (k *Key) Get(options interface{}) ([]byte, error) {
	challenge, err := challengeOf(options)
	if err != nil {
		return nil, err
	}
	k.SignCount++
	clientData := k.clientData("webauthn.get", challenge)
	authData := k.authenticatorData(flagUserPresent, nil)
	clientHash := sha256.Sum256(clientData)
	digest := sha256.Sum256(append(append([]byte{}, authData...), clientHash[:]...))
	signature, err := ecdsa.SignASN1(rand.Reader, k.private, digest[:])
	if err != nil {
		return nil, err
	}
	b64 := base64.RawURLEncoding.EncodeToString
	return json.Marshal(map[string]interface{}{
		"id":    k.CredentialID(),
		"rawId": k.CredentialID(),
		"type":  "public-key",
		"response": map[string]interface{}{
			"clientDataJSON":    b64(clientData),
			"authenticatorData": b64(authData),
			"signature":         b64(signature),
		},
		"clientExtensionResults": map[string]interface{}{},
	})
}
