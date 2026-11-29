package secure

import "testing"

func TestNewTokenLengthAndUniqueness(t *testing.T) {
	seen := make(map[string]bool)
	for i := 0; i < 1000; i++ {
		tok, err := NewToken()
		if err != nil {
			t.Fatal(err)
		}
		if len(tok) != TokenLength {
			t.Fatalf("token length %d, want %d", len(tok), TokenLength)
		}
		if seen[tok] {
			t.Fatalf("duplicate token %q", tok)
		}
		seen[tok] = true
	}
}

func TestHashTokenIsDeterministicAndKeyed(t *testing.T) {
	a := HashToken("abc", "pepper-one")
	if a != HashToken("abc", "pepper-one") {
		t.Fatal("hash is not deterministic")
	}
	if a == HashToken("abc", "pepper-two") {
		t.Fatal("hash ignores the pepper")
	}
	if a == HashToken("abd", "pepper-one") {
		t.Fatal("hash ignores the token")
	}
	if len(a) != 64 {
		t.Fatalf("hash length %d, want 64", len(a))
	}
}

func TestHashIPIsTruncatedAndKeyed(t *testing.T) {
	a := HashIP("203.0.113.9", "salt-one")
	if len(a) != 32 {
		t.Fatalf("ip hash length %d, want 32", len(a))
	}
	if a == HashIP("203.0.113.9", "salt-two") {
		t.Fatal("ip hash ignores the salt")
	}
	if a == HashIP("203.0.113.10", "salt-one") {
		t.Fatal("ip hash ignores the address")
	}
}
