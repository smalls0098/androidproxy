package androidproxy

import (
	"testing"
)

func TestProxy_Start(t *testing.T) {
	p := &Proxy{}
	p.Debug()
	p.Start("0.0.0.0:9977", "smalls", "mmR1laF05uK7eEK")
	select {}
}
