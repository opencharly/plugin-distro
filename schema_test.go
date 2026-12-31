package distro

import (
	"testing"

	"github.com/opencharly/sdk/plugintest"
)

func TestTheSchemaTakesADistroAndNothingElse(t *testing.T) {
	plugintest.Schema(t, map[string]map[string]bool{
		"#Distro": {
			`{}`: true,
			`{"inherits":"arch","inherit_packages":true,"version":"42"}`:                                                                                                        true,
			`{"bootstrap":{"install_cmd":"pacman -S","package":["base"],"cache_mount":[{"dst":"/var/cache","sharing":"shared","owned":true}]}}`:                                 true,
			`{"format":{"pac":{"uninstall_template":"pacman -R {{.Packages}}","present_template":"pacman -Q {{.Packages}}","local_pkg":{"install_template":"i","probe":"p"}}}}`: true,
			`{"base_user":"user","workaround":["no-check-certificate"]}`:                                                                                                        true,
			`{"pacstrap":{"base_package":["base"]},"debootstrap":{"suite":"trixie"}}`:                                                                                           true,
			`{"bootloader":{"install_template":"echo install"},"disk_layout":{"esp_mount_point":"/boot"}}`:                                                                      true,
			`{"installer":{"volume_id":"cidata","file":[{"path":"answers.json","content":"{}"}]},"dnf":{"max_parallel_downloads":5,"fastestmirror":true}}`:                      true,
			`{"install_cmd":"x"}`:                                       false,
			`{"version":"not-a-version"}`:                               false,
			`{"inherits":"Arch"}`:                                       false,
			`{"base_user":"--"}`:                                        false,
			`{"dnf":{"max_parallel_downloads":0}}`:                      false,
			`{"disk_layout":{"esp_mount_point":"boot"}}`:                false,
			`{"format":{"pac":{"validate":[{"field":"","rule":"r"}]}}}`: false,
			`{"installer":{"volume_id":"bad id","file":[]}}`:            false,
			`{"bootstrap":{}}`:                                          false,
		},
	})
}
