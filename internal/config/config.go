package config

// Defaults lock open decisions from APOLLO_CONCEPT_BRIEF (v1).

const (
	NotifierUseDesktopFirst = true
	NotifierFallbackToTerminal = true
	IgnoredStatusInV1 = true
	IncludeMergeAndBotCommits = true
	SeedLastNDefault = 50
)

type Config struct {
	RepoPath           string
	DBPath             string
	SeedLastN          int
	UseDesktopNotify   bool
	FallbackToTerminal bool
	IncludeMergeBot    bool
}

func Default() Config {
	return Config{
		DBPath:             "",
		SeedLastN:          SeedLastNDefault,
		UseDesktopNotify:   NotifierUseDesktopFirst,
		FallbackToTerminal: NotifierFallbackToTerminal,
		IncludeMergeBot:    IncludeMergeAndBotCommits,
	}
}
