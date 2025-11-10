package flows

import "github.com/kfurfles/hfa/config"

func GetScraperNamespace() string {
	return config.SITE_SOURCE_NAMESPACE
}

const (
	Nivel1Namespace = "nivel1-embedding"
)
