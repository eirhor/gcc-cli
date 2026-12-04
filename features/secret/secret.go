// Clankercode

package secret

import (
        "crypto/aes"
        "crypto/cipher"
        "crypto/rand"
        "encoding/base64"
        "errors"
        "os"

        "github.com/zalando/go-keyring"
)

const service, user = "gcc", "master-key"

func masterKey() ([]byte, error) {
    if s := os.Getenv("GCC_MASTER_KEY"); s != "" {
        return base64.StdEncoding.DecodeString(s)
    }

    existingKey, err := keyring.Get(service, user)
    if errors.Is(err, keyring.ErrNotFound) {
        key := make([]byte, 32)
        if _, err := rand.Read(key); err != nil { return nil, err }

        return key, keyring.Set(service, user, base64.StdEncoding.EncodeToString(key))
    }
    if err != nil {
        return nil, err
    }

    return base64.StdEncoding.DecodeString(existingKey)
}

func gcm() (cipher.AEAD, error) {
    key, err := masterKey()
    if err != nil {
        return nil, err
    }

    b, err := aes.NewCipher(key)
    if err != nil {
        return nil, err
    }

    return cipher.NewGCM(b)
}

// Encrypt returns base64(nonce|ciphertext). aad binds it to e.g. the tenant name.
func Encrypt(plain, aad string) (string, error) {
    g, err := gcm()
    if err != nil {
        return "", err
    }

    nonce := make([]byte, g.NonceSize())
    if _, err := rand.Read(nonce); err != nil {
        return "", err
    }

    return base64.StdEncoding.EncodeToString(g.Seal(nonce, nonce, []byte(plain), []byte(aad))), nil
}

func Decrypt(enc, aad string) (string, error) {
    g, err := gcm()
    if err != nil {
        return "", err
    }

    b, err := base64.StdEncoding.DecodeString(enc)
    if err != nil {
        return "", err
    }

    if len(b) < g.NonceSize() {
        return "", errors.New("ciphertext too short")
    }

    p, err := g.Open(nil, b[:g.NonceSize()], b[g.NonceSize():], []byte(aad))
    if err != nil {
        return "", errors.New("cannot decrypt credentials (master key changed?); re-add them")
    }

    return string(p), nil
}
