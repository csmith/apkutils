package apkutils

import "testing"

var apkOrder = []string{
	"0.9",
	"1.0_alpha",
	"1.0_alpha1",
	"1.0_alpha2",
	"1.0_beta",
	"1.0_pre",
	"1.0_rc",
	"1.0_rc1_pre1",
	"1.0_rc1",
	"1.0",
	"1.0-r0",
	"1.0-r1",
	"1.0-r10",
	"1.0~1234",
	"1.0~1234-r1",
	"1.0~2345-r0",
	"1.0_cvs",
	"1.0_svn",
	"1.0_git20250101",
	"1.0_hg",
	"1.0_p",
	"1.0_p1",
	"1.0_p2",
	"1.0_p10",
	"1.0a_rc1",
	"1.0a",
	"1.0a-r1",
	"1.0a_p1",
	"1.0b",
	"1.0.0",
	"1.0.1",
	"1.001",
	"1.0015",
	"1.002",
	"1.09",
	"1.1",
	"1.9",
	"1.10",
	"2",
	"010",
	"2025a-r0",
}

func TestCompareVersions(t *testing.T) {
	for i, a := range apkOrder {
		for j, b := range apkOrder {
			want := 0
			if i < j {
				want = -1
			} else if i > j {
				want = 1
			}
			if got, err := CompareVersions(a, b); err != nil || got != want {
				t.Errorf("CompareVersions(%q, %q) = %d, %v; want %d", a, b, got, err, want)
			}
		}
	}
	if got, err := CompareVersions("01.2", "1.2"); err != nil || got != 0 {
		t.Errorf("the first number compares by value, got %d, %v", got, err)
	}
}

func TestCompareVersionsInvalid(t *testing.T) {
	for _, pair := range [][2]string{{"1.0", "v1.0"}, {"v1.0", "1.0"}} {
		if _, err := CompareVersions(pair[0], pair[1]); err == nil {
			t.Errorf("CompareVersions(%q, %q) should fail", pair[0], pair[1])
		}
	}
}

func TestValidVersion(t *testing.T) {
	for _, v := range []string{"8", "1.2.3.4", "01.02", "2025b-r1", "1.0_p1_pre2~12-r3", "18446744073709551615"} {
		if !ValidVersion(v) {
			t.Errorf("%q should be valid", v)
		}
	}
	for _, v := range []string{
		"", "v1", ".1", "1.", "1..2", "1:2.0", "1.0A", "1.0ab", "1.0a.2", "1.0_foo", "1.0_", "1.2-beta",
		"1.2-r", "1.0-r1-r2", "1.0~", "1.0~12xy", "1.0~12_p1", "1.0-r1~12", "18446744073709551616",
	} {
		if ValidVersion(v) {
			t.Errorf("%q should be invalid", v)
		}
	}
}
