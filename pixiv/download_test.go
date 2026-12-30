package pixiv

import (
	"crypto/md5"
	"encoding/hex"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestDownloadToCache(t *testing.T) {
	illust, err := Works(148843659)
	if err != nil {
		t.Fatal(err)
	}
	err = illust.DownloadToCache(0)
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(illust.Path(0))
	if err != nil {
		t.Fatal(err)
	}
	m := md5.Sum(data)
	ms := hex.EncodeToString(m[:])
	assert.Equal(t, "16ee74eee29ccce9beb08713a5309e8a", ms)
}
