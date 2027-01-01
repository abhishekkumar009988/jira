package security

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"math/big"
	"regexp"
	"strconv"
	"strings"

	"golang.org/x/crypto/argon2"
)

// Argon2id parameters following OWASP Password Storage guidance (fast enough for local dev, strong memory-hard KDF).
const (
	ArgonMemoryKiB uint32 = 64 * 1024 // 64 MiB
	ArgonTime      uint32 = 3
	ArgonThreads   uint8  = 2
	ArgonKeyLen    uint32 = 32
	ArgonSaltLen          = 16
	MinPasswordLen        = 15
	MaxPasswordLen        = 128
)

var commonPasswords = map[string]bool{
	"password1234567":   true,
	"password12345678":  true,
	"123456789012345":   true,
	"1234567890123456":  true,
	"qwertyuiopasdfg":   true,
	"letmein12345678":   true,
	"welcome12345678":   true,
	"admin1234567890":   true,
	"correcthorsebat":   true,
	"changeme1234567":   true,
	"projectos123456":   true,
	"iloveyou1234567":   true,
	"aaaaaaaaaaaaaaa":   true,
	"000000000000000":   true,
	"passw0rd1234567":   true,
	"trustno11234567":   true,
}

var (
	ErrWeakPassword    = errors.New("password violates policy")
	ErrInvalidHash     = errors.New("invalid encoded password hash")
	ErrDecryptFailed   = errors.New("failed to decrypt secret payload")
)

// NormalizeEmail trims whitespace and lowercases domain & address without stripping dots or +tags.
func NormalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

// ValidatePassword enforces passphrase length (15..128 chars by default) and checks the local blocklist.
// Never truncates passwords silently.
func ValidatePassword(password string, minLen int) error {
	if minLen < 12 {
		minLen = MinPasswordLen
	}
	runeCount := len([]rune(password))
	if runeCount < minLen {
		return fmt.Errorf("%w: password must be at least %d characters", ErrWeakPassword, minLen)
	}
	if runeCount > MaxPasswordLen {
		return fmt.Errorf("%w: password must be at most %d characters", ErrWeakPassword, MaxPasswordLen)
	}
	low := strings.ToLower(strings.TrimSpace(password))
	if commonPasswords[low] {
		return fmt.Errorf("%w: this passphrase is too common; please choose a unique passphrase", ErrWeakPassword)
	}
	// Reject repeated single-character strings
	allSame := true
	first := low[0]
	for i := 1; i < len(low); i++ {
		if low[i] != first {
			allSame = false
			break
		}
	}
	if allSame {
		return fmt.Errorf("%w: passphrase cannot consist of a single repeated character", ErrWeakPassword)
	}
	return nil
}

// HashPassword hashes a plaintext password with Argon2id and a CSPRNG salt into PHC format.
func HashPassword(password string) (string, error) {
	salt := make([]byte, ArgonSaltLen)
	if _, err := rand.Read(salt); err != nil {
		return "", err
	}
	hash := argon2.IDKey([]byte(password), salt, ArgonTime, ArgonMemoryKiB, ArgonThreads, ArgonKeyLen)
	b64Salt := base64.RawStdEncoding.EncodeToString(salt)
	b64Hash := base64.RawStdEncoding.EncodeToString(hash)
	return fmt.Sprintf("$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s",
		argon2.Version, ArgonMemoryKiB, ArgonTime, ArgonThreads, b64Salt, b64Hash), nil
}

// VerifyPassword verifies a plaintext password against a stored Argon2id PHC hash in constant time.
func VerifyPassword(password, encoded string) (bool, error) {
	parts := strings.Split(encoded, "$")
	if len(parts) != 6 || parts[1] != "argon2id" {
		return false, ErrInvalidHash
	}
	var mem, timeIter uint32
	var threads uint8
	for _, kv := range strings.Split(parts[3], ",") {
		p := strings.SplitN(kv, "=", 2)
		if len(p) != 2 {
			return false, ErrInvalidHash
		}
		v, err := strconv.ParseUint(p[1], 10, 32)
		if err != nil {
			return false, ErrInvalidHash
		}
		switch p[0] {
		case "m":
			mem = uint32(v)
		case "t":
			timeIter = uint32(v)
		case "p":
			threads = uint8(v)
		}
	}
	salt, err := base64.RawStdEncoding.DecodeString(parts[4])
	if err != nil {
		return false, ErrInvalidHash
	}
	want, err := base64.RawStdEncoding.DecodeString(parts[5])
	if err != nil {
		return false, ErrInvalidHash
	}
	got := argon2.IDKey([]byte(password), salt, timeIter, mem, threads, uint32(len(want)))
	return subtle.ConstantTimeCompare(got, want) == 1, nil
}

// GenerateToken returns a URL-safe CSPRNG token and its SHA-256 hex digest.
func GenerateToken(numBytes int) (raw string, digest string, err error) {
	if numBytes < 16 {
		numBytes = 32
	}
	buf := make([]byte, numBytes)
	if _, err = rand.Read(buf); err != nil {
		return "", "", err
	}
	raw = base64.RawURLEncoding.EncodeToString(buf)
	digest = HashToken(raw)
	return raw, digest, nil
}

// HashToken computes the SHA-256 hex digest stored in PostgreSQL (never store raw tokens).
func HashToken(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}

// ConstantTimeEqualHex compares two hex digests securely.
func ConstantTimeEqualHex(a, b string) bool {
	if len(a) != len(b) || len(a) == 0 {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(a), []byte(b)) == 1
}

// GenerateNumericCode creates a 6-digit verification code via CSPRNG.
func GenerateNumericCode() (string, error) {
	n, err := rand.Int(rand.Reader, big.NewInt(1000000))
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%06d", n.Int64()), nil
}

// GenerateRecoveryCodes returns n human-readable one-time backup codes (XXXX-XXXX-XXXX) and their SHA-256 digests.
func GenerateRecoveryCodes(n int) (plain []string, digests []string, err error) {
	const alphabet = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789"
	plain = make([]string, 0, n)
	digests = make([]string, 0, n)
	for i := 0; i < n; i++ {
		var sb strings.Builder
		for j := 0; j < 12; j++ {
			if j == 4 || j == 8 {
				sb.WriteByte('-')
			}
			idx, rerr := rand.Int(rand.Reader, big.NewInt(int64(len(alphabet))))
			if rerr != nil {
				return nil, nil, rerr
			}
			sb.WriteByte(alphabet[idx.Int64()])
		}
		code := sb.String()
		plain = append(plain, code)
		digests = append(digests, HashToken(strings.ReplaceAll(code, "-", "")))
	}
	return plain, digests, nil
}

// DeriveKey32 derives a 32-byte key from a configured secret using HMAC-SHA256 domain separation.
func DeriveKey32(masterSecret, purpose string) []byte {
	mac := hmac.New(sha256.New, []byte(masterSecret))
	mac.Write([]byte("projectos:v1:" + purpose))
	return mac.Sum(nil)
}

// EncryptSecret encrypts sensitive values (e.g. TOTP secrets, PKCE verifiers) with AES-256-GCM.
func EncryptSecret(key32 []byte, plaintext string) (string, error) {
	block, err := aes.NewCipher(key32)
	if err != nil {
		return "", err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return "", err
	}
	ct := gcm.Seal(nonce, nonce, []byte(plaintext), nil)
	return base64.RawStdEncoding.EncodeToString(ct), nil
}

// DecryptSecret decrypts an AES-256-GCM encrypted payload produced by EncryptSecret.
func DecryptSecret(key32 []byte, encoded string) (string, error) {
	raw, err := base64.RawStdEncoding.DecodeString(encoded)
	if err != nil {
		return "", ErrDecryptFailed
	}
	block, err := aes.NewCipher(key32)
	if err != nil {
		return "", ErrDecryptFailed
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", ErrDecryptFailed
	}
	if len(raw) < gcm.NonceSize() {
		return "", ErrDecryptFailed
	}
	nonce, ct := raw[:gcm.NonceSize()], raw[gcm.NonceSize():]
	pt, err := gcm.Open(nil, nonce, ct, nil)
	if err != nil {
		return "", ErrDecryptFailed
	}
	return string(pt), nil
}

var (
	reBearer = regexp.MustCompile(`(?i)Bearer\s+[A-Za-z0-9._\-]+`)
	reSecret = regexp.MustCompile(`(?i)(password|secret|token|api[_-]?key|totp)=[^&\s,;]+`)
)

// RedactLogMessage strips bearer tokens, passwords, and secrets before persisting audit/log strings.
func RedactLogMessage(s string) string {
	s = reBearer.ReplaceAllString(s, "Bearer [REDACTED]")
	s = reSecret.ReplaceAllString(s, "$1=[REDACTED]")
	return s
}
