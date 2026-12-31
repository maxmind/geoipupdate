package packaging

import (
	"os"
	"testing"

	"go.yaml.in/yaml/v3"
)

func TestGeoIPConfPackageMode(t *testing.T) {
	data, err := os.ReadFile("../.goreleaser.yml")
	if err != nil {
		t.Fatal(err)
	}

	var config struct {
		NFPMS []struct {
			Contents []struct {
				Dst      string `yaml:"dst"`
				FileInfo struct {
					Mode uint32 `yaml:"mode"`
				} `yaml:"file_info"`
			} `yaml:"contents"`
		} `yaml:"nfpms"`
	}
	if err := yaml.Unmarshal(data, &config); err != nil {
		t.Fatal(err)
	}

	for _, nfpm := range config.NFPMS {
		for _, content := range nfpm.Contents {
			if content.Dst != "/etc/GeoIP.conf" {
				continue
			}
			if content.FileInfo.Mode != 0o640 {
				t.Fatalf(
					"/etc/GeoIP.conf package mode = %#o, want %#o",
					content.FileInfo.Mode,
					0o640,
				)
			}
			return
		}
	}
	t.Fatal("/etc/GeoIP.conf is not configured in the package")
}
