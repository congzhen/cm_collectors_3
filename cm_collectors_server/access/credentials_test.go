package access

import (
	"strings"
	"testing"

	"golang.org/x/crypto/bcrypt"
)

func TestCredentialLengthBoundaries(t *testing.T) {
	for _, n := range []int{3, 4, 16, 17} {
		for _, character := range []string{"a", "密", "🔑"} {
			value := strings.Repeat(character, n)
			valid := n >= 4 && n <= 16
			if ValidUsername(value) != valid {
				t.Errorf("username length %d (%s)", n, character)
			}
			hash, err := Password(value)
			if (err == nil) != valid {
				t.Errorf("password length %d (%s): %v", n, character, err)
			}
			if valid && bcrypt.CompareHashAndPassword([]byte(hash), []byte(value)) != nil {
				t.Error("accepted password cannot be verified")
			}
		}
	}
	for _, value := range []string{"", " abc", "abcd ", string([]byte{255, 255, 255, 255})} {
		if ValidUsername(value) {
			t.Errorf("accepted invalid username %q", value)
		}
	}
}
