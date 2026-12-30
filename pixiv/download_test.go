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

func TestPageURL(t *testing.T) {
	u := "https://i.pximg.net/img-original/img/2020/05/28/19/39/02/81918463_p0.png"
	assert.Equal(t, "https://i.pximg.net/img-original/img/2020/05/28/19/39/02/81918463_p3.png", PageURL(u, 3))
}

func TestIsR18(t *testing.T) {
	assert.True(t, IsR18("R-18"))
	assert.True(t, IsR18("r18"))
	assert.False(t, IsR18(""))
	assert.False(t, IsR18("normal"))
}

func TestRemoveR18Keywords(t *testing.T) {
	assert.Equal(t, "foo bar", RemoveR18Keywords("foo R-18 bar"))
	assert.Equal(t, "", RemoveR18Keywords("r18"))
}
