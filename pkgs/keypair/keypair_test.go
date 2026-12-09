package keypair

import (
	"crypto/x509"
	"encoding/pem"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGenerate_ProducesValidPEMPair(t *testing.T) {
	pair, err := Generate()
	require.NoError(t, err)
	require.NotEmpty(t, pair.Public)
	require.NotEmpty(t, pair.Private)

	publicBlock, _ := pem.Decode(pair.Public)
	require.NotNil(t, publicBlock)
	assert.Equal(t, "PUBLIC KEY", publicBlock.Type)

	privateBlock, _ := pem.Decode(pair.Private)
	require.NotNil(t, privateBlock)
	assert.Equal(t, "PRIVATE KEY", privateBlock.Type)

	// The public PEM must parse as a PKIX public key.
	_, err = x509.ParsePKIXPublicKey(publicBlock.Bytes)
	require.NoError(t, err)

	// The private PEM must parse as a PKCS8 private key.
	_, err = x509.ParsePKCS8PrivateKey(privateBlock.Bytes)
	require.NoError(t, err)
}

func TestGenerate_IsUniquePerCall(t *testing.T) {
	a, err := Generate()
	require.NoError(t, err)
	b, err := Generate()
	require.NoError(t, err)

	assert.NotEqual(t, string(a.Private), string(b.Private), "two generated pairs must differ")
}
