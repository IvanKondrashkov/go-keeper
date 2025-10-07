package crypto

const (
	keySize = 32
)

// Crypto представляет менеджер шифрования
type Crypto struct{}

// NewCrypto создает новый экземпляр менеджера шифрования
// Возвращает инициализированный Crypto
func NewCrypto() *Crypto {
	return &Crypto{}
}
