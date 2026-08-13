package password

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestValidatePolicyUsesUnicodeCodePointsAndOriginalBytes(t *testing.T) {
	tests := []struct {
		name, value, email string
		wantErr            bool
	}{
		{"fourteen code points", strings.Repeat("界", 14), "operator@example.com", true},
		{"fifteen code points", strings.Repeat("界", 15), "operator@example.com", false},
		{"one hundred twenty eight", strings.Repeat("界", 128), "operator@example.com", false},
		{"one hundred twenty nine", strings.Repeat("界", 129), "operator@example.com", true},
		{"over five hundred twelve bytes", strings.Repeat("😀", 128) + "a", "operator@example.com", true},
		{"leading and trailing spaces preserved", "  pass phrase 界界界  ", "operator@example.com", false},
		{"control rune rejected", "valid-password\n", "operator@example.com", true},
		{"equals normalized email", "operator@example.com", "operator@example.com", true},
		{"email comparison is exact", " Operator@example.com", "operator@example.com", false},
		{"decomposed unicode not normalized", "e\u0301-password-界界界", "é-password-界界界", false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := Validate(test.value, test.email)
			if (err != nil) != test.wantErr {
				t.Fatalf("Validate() error = %v, wantErr %v", err, test.wantErr)
			}
			if err != nil && !IsPolicyViolation(err) {
				t.Fatalf("error = %v, want policy code", err)
			}
		})
	}
}

func TestArgon2idPHCRoundTripAndExactParameters(t *testing.T) {
	hasher, err := NewHasher(WithRandom(bytes.NewReader(bytes.Repeat([]byte{0x42}, SaltBytes))))
	if err != nil {
		t.Fatal(err)
	}
	phc, err := hasher.Hash("correct horse battery staple")
	if err != nil {
		t.Fatalf("hash: %v", err)
	}
	if !strings.HasPrefix(phc, "$argon2id$v=19$m=65536,t=3,p=1$") {
		t.Fatalf("PHC = %q", phc)
	}
	match, rehash, err := hasher.Verify("correct horse battery staple", phc)
	if err != nil || !match || rehash {
		t.Fatalf("verify = match:%v rehash:%v err:%v", match, rehash, err)
	}
	match, _, err = hasher.Verify("wrong horse battery staple", phc)
	if err != nil || match {
		t.Fatalf("wrong password = match:%v err:%v", match, err)
	}
}

func TestVerifyRejectsMalformedAndExpensivePHCBeforeDeriving(t *testing.T) {
	var calls atomic.Int32
	hasher, err := NewHasher(withDeriver(func([]byte, []byte, uint32, uint32, uint8, uint32) []byte {
		calls.Add(1)
		return make([]byte, KeyBytes)
	}))
	if err != nil {
		t.Fatal(err)
	}
	malformed := []string{
		"not-phc", "$argon2i$v=19$m=65536,t=3,p=1$AA$AA", "$argon2id$v=18$m=65536,t=3,p=1$AA$AA",
		"$argon2id$v=19$m=1048576,t=3,p=1$AAAAAAAAAAAAAAAAAAAAAA$AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA",
		"$argon2id$v=19$m=65536,t=999,p=1$AAAAAAAAAAAAAAAAAAAAAA$AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA",
		"$argon2id$v=19$m=65536,t=3,p=255$AAAAAAAAAAAAAAAAAAAAAA$AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA",
		"$argon2id$v=19$m=65536,t=3,p=1$AA$AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA",
		"$argon2id$v=19$m=65536,t=3,p=1$" + strings.Repeat("A", 2000) + "$AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA",
	}
	for _, phc := range malformed {
		if _, _, err := hasher.Verify("password", phc); !errors.Is(err, ErrInvalidHash) {
			t.Errorf("Verify(%q) error = %v", phc, err)
		}
	}
	if calls.Load() != 0 {
		t.Fatalf("derive called %d times for malformed hashes", calls.Load())
	}
}

func TestVerifySignalsRehashForOlderParameters(t *testing.T) {
	old := Params{MemoryKiB: 32 * 1024, Iterations: 2, Parallelism: 1, SaltBytes: SaltBytes, KeyBytes: KeyBytes}
	hasher, err := NewHasher(WithParams(old), WithRandom(bytes.NewReader(bytes.Repeat([]byte{0x11}, SaltBytes))))
	if err != nil {
		t.Fatal(err)
	}
	phc, err := hasher.Hash("older password hash")
	if err != nil {
		t.Fatal(err)
	}
	current, err := NewHasher()
	if err != nil {
		t.Fatal(err)
	}
	match, rehash, err := current.Verify("older password hash", phc)
	if err != nil || !match || !rehash {
		t.Fatalf("old verify = match:%v rehash:%v err:%v", match, rehash, err)
	}
}

func TestVerifySignalsRehashOnlyWhenStoredParametersAreStrictlyDominated(t *testing.T) {
	t.Parallel()
	current := Params{MemoryKiB: 32 * 1024, Iterations: 3, Parallelism: 2, SaltBytes: SaltBytes, KeyBytes: KeyBytes}
	derive := func(password, salt []byte, iterations, memory uint32, parallelism uint8, keyLength uint32) []byte {
		key := make([]byte, keyLength)
		for index := range key {
			key[index] = password[index%len(password)] ^ salt[index%len(salt)] ^ byte(iterations) ^ byte(memory>>10) ^ parallelism
		}
		return key
	}
	hasher, err := NewHasher(WithParams(current), withDeriver(derive))
	if err != nil {
		t.Fatal(err)
	}
	salt := bytes.Repeat([]byte{0x51}, SaltBytes)
	tests := []struct {
		name       string
		stored     Params
		wantRehash bool
	}{
		{"equal", current, false},
		{"weaker memory", Params{16 * 1024, 3, 2, SaltBytes, KeyBytes}, true},
		{"weaker iterations", Params{32 * 1024, 2, 2, SaltBytes, KeyBytes}, true},
		{"weaker parallelism", Params{32 * 1024, 3, 1, SaltBytes, KeyBytes}, true},
		{"weaker all dimensions", Params{16 * 1024, 2, 1, SaltBytes, KeyBytes}, true},
		{"stronger memory", Params{64 * 1024, 3, 2, SaltBytes, KeyBytes}, false},
		{"stronger iterations", Params{32 * 1024, 4, 2, SaltBytes, KeyBytes}, false},
		{"stronger parallelism", Params{32 * 1024, 3, 3, SaltBytes, KeyBytes}, false},
		{"incomparable memory and iterations", Params{64 * 1024, 2, 2, SaltBytes, KeyBytes}, false},
		{"incomparable memory and parallelism", Params{16 * 1024, 3, 3, SaltBytes, KeyBytes}, false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			key := derive([]byte("dominance password"), salt, test.stored.Iterations, test.stored.MemoryKiB, test.stored.Parallelism, test.stored.KeyBytes)
			encoded := encodePHC(test.stored, salt, key)
			match, rehash, err := hasher.Verify("dominance password", encoded)
			if err != nil || !match || rehash != test.wantRehash {
				t.Fatalf("Verify() = match:%v rehash:%v err:%v, want rehash:%v", match, rehash, err, test.wantRehash)
			}
			match, rehash, err = hasher.Verify("wrong dominance password", encoded)
			if err != nil || match || rehash {
				t.Fatalf("wrong password Verify() = match:%v rehash:%v err:%v", match, rehash, err)
			}
		})
	}
}

func TestHasherLimitsConcurrentArgon2WorkToTwo(t *testing.T) {
	entered := make(chan struct{}, 3)
	release := make(chan struct{})
	var active, peak atomic.Int32
	derive := func(_ []byte, _ []byte, _, _ uint32, _ uint8, keyLen uint32) []byte {
		current := active.Add(1)
		for {
			old := peak.Load()
			if current <= old || peak.CompareAndSwap(old, current) {
				break
			}
		}
		entered <- struct{}{}
		<-release
		active.Add(-1)
		return make([]byte, keyLen)
	}
	hasher, err := NewHasher(WithConcurrency(2), WithRandom(bytes.NewReader(bytes.Repeat([]byte{1}, SaltBytes*3))), withDeriver(derive))
	if err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	for range 3 {
		wg.Add(1)
		go func() { defer wg.Done(); _, _ = hasher.Hash("concurrent password") }()
	}
	for range 2 {
		select {
		case <-entered:
		case <-time.After(time.Second):
			t.Fatal("two hashes did not enter")
		}
	}
	select {
	case <-entered:
		t.Fatal("third hash bypassed semaphore")
	case <-time.After(50 * time.Millisecond):
	}
	close(release)
	wg.Wait()
	if peak.Load() != 2 {
		t.Fatalf("peak concurrency = %d, want 2", peak.Load())
	}
}

func TestHasherObservesBoundedQueueAndWorkWithoutPasswordData(t *testing.T) {
	observer := &recordingArgonObserver{}
	hasher, err := NewHasher(
		WithRandom(bytes.NewReader(bytes.Repeat([]byte{1}, SaltBytes))),
		WithObserver(observer),
		withDeriver(func([]byte, []byte, uint32, uint32, uint8, uint32) []byte { return make([]byte, KeyBytes) }),
	)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := hasher.Hash("secret password absent from observer"); err != nil {
		t.Fatal(err)
	}
	if observer.operation != OperationHash || observer.queue < 0 || observer.work < 0 {
		t.Fatalf("observation = operation:%q queue:%v work:%v", observer.operation, observer.queue, observer.work)
	}
}

type recordingArgonObserver struct {
	operation Operation
	queue     time.Duration
	work      time.Duration
}

func (o *recordingArgonObserver) ObserveArgon2(_ context.Context, operation Operation, queue, work time.Duration) {
	o.operation, o.queue, o.work = operation, queue, work
}

func TestHashPropagatesRandomFailureWithoutDeriving(t *testing.T) {
	var called atomic.Bool
	hasher, err := NewHasher(WithRandom(errorReader{}), withDeriver(func([]byte, []byte, uint32, uint32, uint8, uint32) []byte { called.Store(true); return nil }))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := hasher.Hash("long enough password"); !errors.Is(err, ErrRandom) {
		t.Fatalf("Hash error = %v", err)
	}
	if called.Load() {
		t.Fatal("derived after RNG failure")
	}
}

func TestVirtualHashUsesCurrentParameters(t *testing.T) {
	hasher, err := NewHasher(WithRandom(bytes.NewReader(bytes.Repeat([]byte{0x22}, SaltBytes))))
	if err != nil {
		t.Fatal(err)
	}
	phc, err := hasher.VirtualHash()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(phc, "$argon2id$v=19$m=65536,t=3,p=1$") {
		t.Fatalf("virtual PHC = %q", phc)
	}
	match, rehash, err := hasher.Verify("travel-china-virtual-password", phc)
	if err != nil || !match || rehash {
		t.Fatalf("virtual verify = match:%v rehash:%v err:%v", match, rehash, err)
	}
}

type errorReader struct{}

func (errorReader) Read([]byte) (int, error) { return 0, errors.New("rng failed") }
