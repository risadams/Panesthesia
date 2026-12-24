//go:build linux

package chromium

import (
	"os/exec"
	"testing"
)

func TestZZWhyEdgeStops(t *testing.T) {
	for _, line := range []string{
		"command -v microsoft-edge-stable google-chrome-stable; ls -la $(readlink -f $(command -v microsoft-edge-stable)) $(dirname $(readlink -f $(command -v microsoft-edge-stable))) | head -60",
		"sysctl kernel.apparmor_restrict_unprivileged_userns; ls /etc/apparmor.d | grep -i -e edge -e chrom; env | grep -i -e chrome -e edge",
		"timeout 8 microsoft-edge-stable --headless=new --host-resolver-rules='MAP * ~NOTFOUND' --user-data-dir=$(mktemp -d) --remote-debugging-pipe 3</dev/zero 4>/dev/null 2>&1 | head -c 3000; echo; echo exit ${PIPESTATUS[0]}",
	} {
		out, err := exec.Command("bash", "-c", line).CombinedOutput()
		t.Logf("%s\n%v", out, err)
	}
	t.Fail()
}
