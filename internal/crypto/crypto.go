package crypto

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"io"
)

// EncryptData шифрует данные пользователя
// Принимает:
// - data: данные пользователя
// - key: ключ шифрования
// Возвращает зашифрованный массив байт или ошибку
func (c *Crypto) EncryptData(data, key []byte) ([]byte, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}

	nonce := make([]byte, gcm.NonceSize())
	if _, err = io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, err
	}

	ciphertext := gcm.Seal(nonce, nonce, data, nil)
	return ciphertext, nil
}

// DecryptData дешифрует данные пользователя
// Принимает:
// - ciphertext: зашифрованные данные пользователя
// - key: ключ шифрования
// Возвращает дешифрованный массив байт или ошибку
func (c *Crypto) DecryptData(ciphertext, key []byte) ([]byte, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}

	nonceSize := gcm.NonceSize()
	if len(ciphertext) < nonceSize {
		return nil, err
	}

	nonce, ciphertext := ciphertext[:nonceSize], ciphertext[nonceSize:]
	plaintext, err := gcm.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return nil, err
	}
	return plaintext, nil
}

// DeriveKey создает ключ путем циклического применения XOR между байтами пароля и соли
func (c *Crypto) DeriveKey(password, salt []byte) []byte {
	key := make([]byte, keySize)
	for i := 0; i < len(key); i++ {
		key[i] = password[i%len(password)] ^ salt[i%len(salt)]
	}
	return key
}
