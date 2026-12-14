package password

import "testing"

func TestHashAndVerify(t *testing.T) {
	hash, err := Hash("SecurePassword123!")
	if err != nil {
		t.Fatal(err)
	}
	if hash == "SecurePassword123!" {
		t.Fatal("password was stored as plaintext")
	}
	ok, err := Verify(hash, "SecurePassword123!")
	if err != nil || !ok {
		t.Fatalf("correct password verification = %v, %v", ok, err)
	}
	ok, err = Verify(hash, "wrong-password")
	if err != nil || ok {
		t.Fatalf("incorrect password verification = %v, %v", ok, err)
	}
}

func TestHashUsesDifferentSalts(t *testing.T) {
	first, err := Hash("SecurePassword123!")
	if err != nil {
		t.Fatal(err)
	}
	second, err := Hash("SecurePassword123!")
	if err != nil {
		t.Fatal(err)
	}
	if first == second {
		t.Fatal("identical passwords received the same encoded hash")
	}
}
