package openstint

import "testing"

func TestParsePassingExampleFromProtocolPage(t *testing.T) {
	v, err := Parse("P 1618706341 OPN 1615544 3.50 64 89113 24.3")
	if err != nil {
		t.Fatal(err)
	}
	p := v.(*Passing)
	if p.TransponderID != 1615544 || p.Type != "OPN" || p.Hits != 64 || p.TimestampMs != 1618706341 {
		t.Fatalf("%+v", p)
	}
}

func TestParseStatusExample(t *testing.T) {
	v, err := Parse("S 1792040804 -41.2333267 5.08 77 52 2.95")
	if err != nil || v.(*Status).NoisePower > -41 {
		t.Fatalf("%v %v", v, err)
	}
}

func TestExtraFieldsTolerated(t *testing.T) {
	if _, err := Parse("P 1 AMB 0 -3 4 5 6 future"); err != nil {
		t.Fatal(err)
	}
}

func TestSkipAndBad(t *testing.T) {
	if _, err := Parse("T 1 OPN 2 3"); err != ErrSkip {
		t.Fatal("T should skip")
	}
	if _, err := Parse("P 1 OPN"); err == nil {
		t.Fatal("short passing should fail")
	}
}
