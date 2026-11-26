package agent

import "time"

// slog
const SlogGroupName = "AGENT"
const SlogAuthor = "agent"

// retry
const RetryGetTAPReadChannel = 3
const RetryGetCoreReadChannel = 3
const RetryTimeBackoff = 1 * time.Second
