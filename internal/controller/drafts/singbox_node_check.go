package drafts

import (
	"context"
	"fmt"
	"time"

	catalog "github.com/wcyws/xui/internal/contracts/coreversions"
	derrors "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/controller/sshtransport"
	"github.com/wcyws/xui/internal/xraymodel/compiler"
)

type singBoxNodeRunner interface {
	Run(context.Context, string, string, []byte) (sshtransport.CommandResult, error)
}

// Only the fixed native catalog values enter the command. The shell and its
// identity checks do not consume the configuration stdin; the verified
// official checker receives those bytes directly, on the selected Node.
const singBoxNodeCheckCommand = `sh -c '
PATH=/usr/bin:/bin; export PATH
exec 2>/dev/null
binary=/opt/xui/cores/sing-box/%[1]s/sing-box
case "$(uname -m </dev/null)" in
  x86_64|amd64) expected=%[2]s;;
  aarch64|arm64) expected=%[3]s;;
  *) exit 2;;
esac
sum=$(sha256sum "$binary" </dev/null) || exit 2
[ "${sum%%%% *}" = "$expected" ] || exit 2
version=$("$binary" version </dev/null) || exit 2
first=${version%%%%
*}
[ "$first" = "sing-box version %[1]s" ] || exit 2
"$binary" check --disable-color -c stdin >/dev/null
case "$?" in
  0) printf "xui-sing-box-check:passed\n";;
  1) printf "xui-sing-box-check:rejected\n";;
  *) exit 2;;
esac
'`

func checkSingBoxNode(ctx context.Context, runner singBoxNodeRunner, nodeID string, config []byte) error {
	if runner == nil {
		return singBoxNodeCheckerUnavailable(nodeID, nil)
	}
	version := compiler.SingBoxTargetVersion
	amd64, amd64OK := catalog.LookupAsset(catalog.SingBox, version, "amd64")
	arm64, arm64OK := catalog.LookupAsset(catalog.SingBox, version, "arm64")
	if !amd64OK || !arm64OK {
		return singBoxNodeCheckerUnavailable(nodeID, nil)
	}
	command := fmt.Sprintf(singBoxNodeCheckCommand, version, amd64.BinarySHA256, arm64.BinarySHA256)
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	result, err := runner.Run(ctx, nodeID, command, config)
	if err != nil {
		return singBoxNodeCheckerUnavailable(nodeID, singBoxNodeCheckCause{err})
	}
	if ctx.Err() != nil {
		return singBoxNodeCheckerUnavailable(nodeID, ctx.Err())
	}
	if result.ExitCode != 0 || len(result.Stderr) != 0 {
		return singBoxNodeCheckerUnavailable(nodeID, nil)
	}
	switch string(result.Stdout) {
	case "xui-sing-box-check:passed\n":
		return nil
	case "xui-sing-box-check:rejected\n":
		return derrors.Invalid("所选节点的 sing-box 1.14.4 官方校验拒绝本次编译配置。", validationOperation,
			"path", "config", "validation_code", "singbox.config_rejected", "exit_code", "1")
	default:
		return singBoxNodeCheckerUnavailable(nodeID, nil)
	}
}

func singBoxNodeCheckerUnavailable(nodeID string, cause error) error {
	return derrors.Unavailable("TLS 证书与私钥路径指向目标节点文件，本次未能在所选节点执行 sing-box 1.14.4 官方校验。", validationOperation,
		"phase", "node_checker", "node_id", nodeID).WithWrap(cause)
}

// Keep the existing transport cause available to callers without rendering
// any remote exit text (including signal messages) in errors or logs.
type singBoxNodeCheckCause struct{ cause error }

func (c singBoxNodeCheckCause) Error() string { return "target SSH check failed" }
func (c singBoxNodeCheckCause) Unwrap() error { return c.cause }
