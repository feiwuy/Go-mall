package errx

import "testing"

func TestWithMessage(t *testing.T) {
	custom := WithMessage(ErrUnauthorized, "登录失效,请重新登录")
	if custom.Status != 401 || custom.Code != 401 || custom.Message != "登录失效,请重新登录" {
		t.Fatalf("unexpected error: %+v", custom)
	}
	if ErrUnauthorized.Message != "Unauthorized" || custom == ErrUnauthorized {
		t.Fatal("WithMessage must not modify the shared error")
	}
}
