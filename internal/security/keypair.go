package security

import (
	"crypto/mldsa"
	"os"
	"path/filepath"

	"github.com/smtdfc/nagare/core/configuration"
	"github.com/smtdfc/nagare/core/utils"
)

type KeyPair struct {
	Public  []byte
	Private []byte
}

type KeyManager struct {
	keyStorePath string
}

func (k *KeyManager) generate() (*KeyPair, error) {
	privateKey, err := mldsa.GenerateKey(mldsa.MLDSA65())
	if err != nil {
		return nil, err
	}

	publicKey := privateKey.PublicKey()

	return &KeyPair{
		Public:  privateKey.Bytes(),
		Private: publicKey.Bytes(),
	}, nil
}

func (k *KeyManager) getPaths(name string) (string, string, string) {
	keyPath := filepath.Join(k.keyStorePath, utils.Base64(name))
	publicKeyPath := filepath.Join(keyPath, utils.Base64(name+"_pub"))
	privateKeyPath := filepath.Join(keyPath, utils.Base64(name+"_private"))

	return keyPath, publicKeyPath, privateKeyPath
}

func (k *KeyManager) Save(name string, keyPair *KeyPair) error {
	_, pubKeyPath, priKeyPath := k.getPaths(name)
	err := os.WriteFile(pubKeyPath, keyPair.Public, 0600)
	if err != nil {
		return err
	}

	err = os.WriteFile(priKeyPath, keyPair.Private, 0600)
	if err != nil {
		return err
	}

	return nil
}

func (k *KeyManager) Load(name string) (*KeyPair, error) {
	_, pubKeyPath, priKeyPath := k.getPaths(name)

	publicKey, err := os.ReadFile(pubKeyPath)
	if err != nil {
		return nil, err
	}

	privateKey, err := os.ReadFile(priKeyPath)
	if err != nil {
		return nil, err
	}

	return &KeyPair{
		Public:  publicKey,
		Private: privateKey,
	}, nil
}

func (k *KeyManager) EnsureKey(name string) (*KeyPair, error) {
	keyPath, _, _ := k.getPaths(name)
	exist, err := utils.PathExists(keyPath)
	if err != nil {
		return nil, err
	}

	if !exist {
		newKeyPair, err := k.generate()
		if err != nil {
			return nil, err
		}

		err = k.Save(name, newKeyPair)
		if err != nil {
			return nil, err
		}

		return newKeyPair, nil
	}

	return k.Load(name)
}

// @Injectable
func NewKeyManager(config *configuration.Configuration) *KeyManager {
	keyStorePath := filepath.Join(config.DataDir, "keys")
	os.MkdirAll(keyStorePath, 0700)
	return &KeyManager{
		keyStorePath: keyStorePath,
	}
}
