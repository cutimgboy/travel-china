package password

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/cutimgboy/travel-china/backend/internal/identity/domain"
	"golang.org/x/crypto/argon2"
)

const (
	MemoryKiB          uint32 = 64 * 1024
	Iterations         uint32 = 3
	Parallelism        uint8  = 1
	SaltBytes                 = 16
	KeyBytes                  = 32
	DefaultConcurrency        = 2
	virtualPassword           = "travel-china-virtual-password"
	maxMemoryKiB       uint32 = MemoryKiB
	maxIterations      uint32 = 10
	maxParallelism     uint8  = 4
)

var (
	ErrInvalidHash = errors.New("invalid password hash")
	ErrRandom      = errors.New("password random source failed")
)

func Validate(value, normalizedEmail string) error {
	count := utf8.RuneCountInString(value)
	if !utf8.ValidString(value) || count < 15 || count > 128 || len(value) > 512 || value == normalizedEmail {
		return &domain.Error{Code: domain.CodePasswordPolicyViolation}
	}
	for _, r := range value {
		if !unicode.IsPrint(r) {
			return &domain.Error{Code: domain.CodePasswordPolicyViolation}
		}
	}
	return nil
}

func IsPolicyViolation(err error) bool { return domain.IsCode(err, domain.CodePasswordPolicyViolation) }

func (h *Hasher) ValidHash(encoded string) bool { _, _, _, err := parsePHC(encoded); return err == nil }

type Params struct {
	MemoryKiB   uint32
	Iterations  uint32
	Parallelism uint8
	SaltBytes   uint32
	KeyBytes    uint32
}

func CurrentParams() Params {
	return Params{MemoryKiB: MemoryKiB, Iterations: Iterations, Parallelism: Parallelism, SaltBytes: SaltBytes, KeyBytes: KeyBytes}
}

type deriveFunc func(password, salt []byte, iterations, memory uint32, parallelism uint8, keyLength uint32) []byte

type Hasher struct {
	params    Params
	random    io.Reader
	semaphore chan struct{}
	derive    deriveFunc
	randomMu  sync.Mutex
	observer  Observer
}

type Operation string

const (
	OperationHash   Operation = "hash"
	OperationVerify Operation = "verify"
)

type Observer interface {
	ObserveArgon2(context.Context, Operation, time.Duration, time.Duration)
}

type Option func(*Hasher) error

func WithParams(params Params) Option { return func(h *Hasher) error { h.params = params; return nil } }
func WithRandom(random io.Reader) Option {
	return func(h *Hasher) error {
		if random == nil {
			return errors.New("nil random source")
		}
		h.random = random
		return nil
	}
}
func WithConcurrency(limit int) Option {
	return func(h *Hasher) error {
		if limit <= 0 {
			return errors.New("password concurrency must be positive")
		}
		h.semaphore = make(chan struct{}, limit)
		return nil
	}
}
func WithObserver(observer Observer) Option {
	return func(h *Hasher) error {
		if observer == nil {
			return errors.New("nil password observer")
		}
		h.observer = observer
		return nil
	}
}
func withDeriver(derive deriveFunc) Option {
	return func(h *Hasher) error {
		if derive == nil {
			return errors.New("nil argon2 deriver")
		}
		h.derive = derive
		return nil
	}
}

func NewHasher(options ...Option) (*Hasher, error) {
	hasher := &Hasher{params: CurrentParams(), random: rand.Reader, semaphore: make(chan struct{}, DefaultConcurrency), derive: argon2.IDKey}
	for _, option := range options {
		if err := option(hasher); err != nil {
			return nil, err
		}
	}
	if !validConfiguredParams(hasher.params) {
		return nil, errors.New("invalid argon2 parameters")
	}
	return hasher, nil
}

func validConfiguredParams(params Params) bool {
	return params.MemoryKiB >= 8*1024 && params.MemoryKiB <= maxMemoryKiB && params.Iterations > 0 && params.Iterations <= maxIterations &&
		params.Parallelism > 0 && params.Parallelism <= maxParallelism && params.SaltBytes == SaltBytes && params.KeyBytes == KeyBytes
}

func (h *Hasher) Hash(password string) (string, error) {
	salt := make([]byte, h.params.SaltBytes)
	h.randomMu.Lock()
	_, randomErr := io.ReadFull(h.random, salt)
	h.randomMu.Unlock()
	if randomErr != nil {
		return "", fmt.Errorf("%w", ErrRandom)
	}
	key := h.deriveBounded(OperationHash, []byte(password), salt, h.params)
	return encodePHC(h.params, salt, key), nil
}

func (h *Hasher) VirtualHash() (string, error) { return h.Hash(virtualPassword) }

func (h *Hasher) Verify(password, encoded string) (match, needsRehash bool, err error) {
	params, salt, expected, err := parsePHC(encoded)
	if err != nil {
		return false, false, err
	}
	actual := h.deriveBounded(OperationVerify, []byte(password), salt, params)
	match = subtle.ConstantTimeCompare(actual, expected) == 1
	return match, match && strictlyDominated(params, h.params), nil
}

func strictlyDominated(stored, current Params) bool {
	noStronger := stored.MemoryKiB <= current.MemoryKiB && stored.Iterations <= current.Iterations && stored.Parallelism <= current.Parallelism
	strictlyWeaker := stored.MemoryKiB < current.MemoryKiB || stored.Iterations < current.Iterations || stored.Parallelism < current.Parallelism
	return noStronger && strictlyWeaker && stored.SaltBytes == current.SaltBytes && stored.KeyBytes == current.KeyBytes
}

func (h *Hasher) deriveBounded(operation Operation, password, salt []byte, params Params) []byte {
	queuedAt := time.Now()
	h.semaphore <- struct{}{}
	defer func() { <-h.semaphore }()
	workStartedAt := time.Now()
	key := h.derive(password, salt, params.Iterations, params.MemoryKiB, params.Parallelism, params.KeyBytes)
	if h.observer != nil {
		h.observer.ObserveArgon2(context.Background(), operation, workStartedAt.Sub(queuedAt), time.Since(workStartedAt))
	}
	return key
}

func encodePHC(params Params, salt, key []byte) string {
	encoding := base64.RawStdEncoding
	return fmt.Sprintf("$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s", argon2.Version, params.MemoryKiB, params.Iterations, params.Parallelism, encoding.EncodeToString(salt), encoding.EncodeToString(key))
}

func parsePHC(encoded string) (Params, []byte, []byte, error) {
	if len(encoded) > 512 {
		return Params{}, nil, nil, ErrInvalidHash
	}
	parts := strings.Split(encoded, "$")
	if len(parts) != 6 || parts[0] != "" || parts[1] != "argon2id" || parts[2] != "v=19" {
		return Params{}, nil, nil, ErrInvalidHash
	}
	fields := strings.Split(parts[3], ",")
	if len(fields) != 3 {
		return Params{}, nil, nil, ErrInvalidHash
	}
	memory, errMemory := parseUintField(fields[0], "m=", 32)
	iterations, errIterations := parseUintField(fields[1], "t=", 32)
	parallelism, errParallelism := parseUintField(fields[2], "p=", 8)
	if errMemory != nil || errIterations != nil || errParallelism != nil {
		return Params{}, nil, nil, ErrInvalidHash
	}
	params := Params{MemoryKiB: uint32(memory), Iterations: uint32(iterations), Parallelism: uint8(parallelism), SaltBytes: SaltBytes, KeyBytes: KeyBytes}
	if !validConfiguredParams(params) {
		return Params{}, nil, nil, ErrInvalidHash
	}
	encoding := base64.RawStdEncoding
	salt, err := encoding.DecodeString(parts[4])
	if err != nil || len(salt) != SaltBytes {
		return Params{}, nil, nil, ErrInvalidHash
	}
	key, err := encoding.DecodeString(parts[5])
	if err != nil || len(key) != KeyBytes {
		return Params{}, nil, nil, ErrInvalidHash
	}
	return params, salt, key, nil
}

func parseUintField(value, prefix string, bits int) (uint64, error) {
	if !strings.HasPrefix(value, prefix) || len(value) == len(prefix) {
		return 0, ErrInvalidHash
	}
	return strconv.ParseUint(strings.TrimPrefix(value, prefix), 10, bits)
}
