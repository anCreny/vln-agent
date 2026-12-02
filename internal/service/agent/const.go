package agent

import "time"

// slog
const SlogAuthor = "agent"

// retry
const RetryGetTAPReadChannel = 3
const RetryGetCoreReadChannel = 3
const RetryTimeBackoff = 1 * time.Second

// buffer
const BufferCapacity = 1000
