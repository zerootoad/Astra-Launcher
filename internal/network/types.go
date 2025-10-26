package network

import "net/http"

type Downloader struct {
	HTTPClient *http.Client
}

type DownloadType string

const (
	DownloadJavaRuntime DownloadType = "java"
	DownloadLibrary     DownloadType = "library"
	DownloadVersion     DownloadType = "version"
	DownloadAsset       DownloadType = "asset"
)

type DownloadTask struct {
	URL  string
	Path string
	Sha1 string
	Type DownloadType
}
