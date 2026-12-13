package create

import (
	"fmt"
	"testing"

	"familyquest-backend/pkg/password"
)

func TestUseCase_Create(t *testing.T) {
	hasher := password.NewHasher()

	fmt.Println(hasher.Hash("153531"))
}
