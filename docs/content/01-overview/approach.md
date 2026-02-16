# servd - Cross-Platform Service Manager

Design specification and implementation reference for `servd`, a unified service manager for Linux, macOS, and Windows.

---

## Design Principles

1. **Explicit over implicit** - All configuration is declarative with no hidden behavior
2. **Local-first** - Version-controlled service definitions, bbolt state, zero network dependencies
3. **Automation-friendly** - Scriptable commands, structured output, no interactive prompts
4. **Platform abstraction** - Single interface across all platforms via `kardianos/service`
5. **Fail-safe** - Destructive operations require confirmation, validation before changes

---

## Command Reference

### Service Lifecycle

```bash
servd init <name> [--file <path>] [--template <type>]
servd edit <name>
servd install <name>
servd uninstall <name> [--confirm]
servd start <name>
servd stop <name>
servd restart <name>
servd enable <name>
servd disable <name>
```

### Inspection & Monitoring

```bash
servd status [name] [--format <fmt>]
servd show <name> [--format <fmt>]
servd logs <name> [--follow] [--lines <n>] [--since <duration>]
servd list [--all] [--format <fmt>] [--status <state>] [--watch]
```

### Internal

```bash
servd daemon                    # Run servd as system service (internal use)
servd validate <name>           # Validate service definition
```

### Global Flags

```bash
--config, -c <path>             # Custom config file location
--verbose, -v                   # Verbose output
--quiet, -q                     # Errors only
--no-color                      # Disable colored output
```

---

## Service Types

### binary

Compiled executables or interpreter commands run directly by servd.

```toml
[service]
type = "binary"

[execution]
command = "/usr/local/bin/myapp"
args = ["--port", "8080"]
```

**Examples:** Go binaries, Node.js apps (`node server.js`), Python apps (`python3 main.py`)

**Behavior:** servd spawns the process and monitors it directly.

### shell-script

Scripts requiring shell interpretation.

```toml
[service]
type = "shell-script"

[execution]
command = "/opt/scripts/backup.sh"
shell = "/bin/bash"
```

**Examples:** Bash scripts, scripts with shell-specific features (pipes, globs)

**Behavior:** servd wraps execution in specified shell (auto-detects from shebang if not specified).

### daemon

servd itself running as a system service, managing other services.

```toml
[service]
type = "daemon"

[execution]
command = "/usr/local/bin/servd"
args = ["daemon"]
```

**Use case:** Production deployment where servd must survive reboots and run as a system service.

**Behavior:** Registers servd with OS service manager (systemd/launchd/Windows Service Manager).

---

## Configuration Files

### Global Config: `servd.toml`

**Location:**

- Linux/macOS: `~/.config/servd/servd.toml`
- Windows: `%APPDATA%/servd/servd.toml`

```toml
[runtime]
editor = "nvim"                              # Editor for 'servd edit'
services_dir = "~/.config/servd/services"    # Service definitions
state_db = "~/.config/servd/state.db"        # bbolt state database
color = true                                  # Colored output
output_format = "table"                       # table|json|yaml|tsv|csv

[logging]
# servd's own logs (not service logs)
level = "info"                               # debug|info|warn|error
file = "~/.config/servd/servd.log"
max_size_mb = 10
max_backups = 5
max_age_days = 30
compress = true

[services]
# Defaults for all services (overridable per-service)
logs_dir = "~/.config/servd/logs"
log_max_size_mb = 100
log_max_backups = 10
log_max_age_days = 30

restart_policy = "on-failure"                # always|on-failure|never
restart_max_retries = 5
restart_backoff = "exponential"              # exponential|fixed
restart_delay_seconds = 5

health_check_interval = 30
health_check_timeout = 10
```

### Service Definition: `<service-name>.toml`

**Location:** `~/.config/servd/services/<service-name>.toml`

```toml
[service]
name = "my-app"
description = "My Application Service"
version = "1.0.0"
type = "binary"                              # binary|shell-script|daemon
enabled = true                               # Start at boot

[execution]
command = "/usr/local/bin/myapp"
args = ["--config", "/etc/myapp/config.yaml"]
working_dir = "/var/lib/myapp"
user = "appuser"                             # Unix only
group = "appgroup"                           # Unix only
shell = "/bin/bash"                          # For shell-script type only

[execution.env]
NODE_ENV = "production"
API_KEY = "${API_KEY}"                       # Reference system env vars
LOG_LEVEL = "info"

[restart]
policy = "on-failure"                        # always|on-failure|never
max_retries = 5
backoff = "exponential"                      # exponential|fixed
delay = 5
restart_on_exit_codes = [1, 2, 255]
dont_restart_on_exit_codes = [0]

[health]
type = "http"                                # none|http|tcp|command|file
interval = 30
timeout = 10

# HTTP check
http_url = "http://localhost:8080/health"
http_method = "GET"
http_expected_status = 200

# TCP check
# tcp_host = "localhost"
# tcp_port = 8080

# Command check
# command = "/usr/local/bin/check-health.sh"
# expected_exit_code = 0

# File check
# file_path = "/var/run/myapp.pid"

[logging]
stdout_file = "{services.logs_dir}/{service.name}_stdout.log"
stderr_file = "{services.logs_dir}/{service.name}_stderr.log"
# combined_file = "{services.logs_dir}/{service.name}.log"

max_size_mb = 100
max_backups = 10
max_age_days = 30
compress = true

[dependencies]
requires = ["database", "redis"]             # Hard dependencies
wants = ["monitoring"]                       # Soft dependencies
before = []                                  # Start after these

[hooks]
pre_start = "/usr/local/bin/myapp-pre-start.sh"
post_start = "/usr/local/bin/myapp-post-start.sh"
pre_stop = "/usr/local/bin/myapp-pre-stop.sh"
post_stop = "/usr/local/bin/myapp-post-stop.sh"
timeout = 30

[limits]
# Platform-dependent, best-effort
# cpu_percent = 50
# memory_mb = 512
# max_files = 1024

[notifications]
# webhook_url = "https://hooks.slack.com/services/XXX"
# events = ["fail", "recover"]
# command = "/usr/local/bin/notify.sh {event} {service} {status}"
```

---

## Variable Interpolation

Service definitions support template variables:

```toml
# Global config references
{services.logs_dir}              # From servd.toml [services] logs_dir
{runtime.services_dir}           # From servd.toml [runtime] services_dir

# Service-specific
{service.name}                   # Current service name
{service.type}                   # Current service type

# Environment variables
${HOME}                          # User home directory
${USER}                          # Current user
${API_KEY}                       # Any environment variable
```

---

## File Structure

```
~/.config/servd/
├── servd.toml                   # Global configuration
├── state.db                     # bbolt state database
├── servd.log                    # servd's own logs
├── services/                    # Service definitions
│   ├── my-app.toml
│   ├── database.toml
│   └── nginx.toml
└── logs/                        # Service logs
    ├── my-app_stdout.log
    ├── my-app_stderr.log
    ├── database.log
    └── nginx.log
```

---

## Architecture

### Component Layers

```
┌─────────────────────────────────────┐
│  CLI Layer (cobra)                  │  Commands, flags, validation
├─────────────────────────────────────┤
│  Business Logic                     │  Service management, lifecycle
├─────────────────────────────────────┤
│  Storage Layer                      │  Config parsing, state DB (bbolt)
├─────────────────────────────────────┤
│  Platform Adapter                   │  kardianos/service wrapper
└─────────────────────────────────────┘
```

### Core Interfaces

```go
type Service interface {
    Start(ctx context.Context) error
    Stop(ctx context.Context) error
    Restart(ctx context.Context) error
    Status() ServiceStatus
    Logs(lines int) ([]string, error)
}

type ServiceStatus struct {
    Name       string
    State      string        // running|stopped|failed|disabled
    PID        int
    Uptime     time.Duration
    ExitCode   int
    LastStart  time.Time
    FailCount  int
}
```

### State Management

**bbolt Bucket Structure:**

```
state.db (bbolt)
├── services/                    # Main service state
│   ├── my-app → {state, pid, started_at, stopped_at, exit_code, fail_count}
│   ├── database → {...}
│   └── nginx → {...}
├── logs/                        # Service log metadata
│   ├── my-app → {last_rotation, current_size}
│   └── database → {...}
└── metadata/                    # servd metadata
    ├── version → "1.0.0"
    └── schema_version → "1"
```

**Service State Schema (JSON-encoded):**

```go
type ServiceState struct {
    Name       string    `json:"name"`
    State      string    `json:"state"`          // running|stopped|failed|disabled
    PID        int       `json:"pid"`
    StartedAt  time.Time `json:"started_at"`
    StoppedAt  time.Time `json:"stopped_at"`
    ExitCode   int       `json:"exit_code"`
    FailCount  int       `json:"fail_count"`
    LastError  string    `json:"last_error,omitempty"`
}
```

**Basic Operations:**

```go
// Open database
db, err := bbolt.Open("state.db", 0600, &bbolt.Options{Timeout: 1 * time.Second})

// Save service state
db.Update(func(tx *bbolt.Tx) error {
    bucket := tx.Bucket([]byte("services"))
    encoded, _ := json.Marshal(state)
    return bucket.Put([]byte(serviceName), encoded)
})

// Read service state
db.View(func(tx *bbolt.Tx) error {
    bucket := tx.Bucket([]byte("services"))
    data := bucket.Get([]byte(serviceName))
    return json.Unmarshal(data, &state)
})
```

---

## Implementation Details

### Process Supervision

**Signal Handling:**

- `SIGTERM` → Graceful shutdown (default)
- `SIGKILL` → Force kill (after timeout)
- Platform-specific signals handled by `kardianos/service`

**Restart Logic:**

```
1. Service exits with code X
2. Check restart_on_exit_codes / dont_restart_on_exit_codes
3. If should restart:
   - Increment fail_count
   - Check against max_retries
   - Calculate backoff delay (exponential or fixed)
   - Wait delay duration
   - Attempt restart
4. If max_retries exceeded → mark as failed, stop retrying
```

### Log Capture

**Approach:** Pipe stdout/stderr through Go io.MultiWriter:

- Write to rotating log files (using `lumberjack` or similar)
- Optionally write to servd's internal logging
- Preserve original output streams for debugging

### Dependency Resolution

**Strategy:** Simple topological sort

- Build directed graph from `requires` and `wants`
- Detect circular dependencies (fail validation)
- Start services in dependency order
- Stop services in reverse dependency order

**Behavior:**

- `requires`: Hard dependency, fail if not running
- `wants`: Soft dependency, warn but continue
- `before`: Ordering hint only

### Health Checks

**Implementation per type:**

```go
type HealthChecker interface {
    Check(ctx context.Context) error
}

// HTTP: Simple GET request, check status code
type HTTPHealthCheck struct {
    URL            string
    Method         string
    ExpectedStatus int
    Timeout        time.Duration
}

// TCP: Dial and close connection
type TCPHealthCheck struct {
    Host    string
    Port    int
    Timeout time.Duration
}

// Command: Execute and check exit code
type CommandHealthCheck struct {
    Command          string
    Args             []string
    ExpectedExitCode int
    Timeout          time.Duration
}

// File: Check file existence
type FileHealthCheck struct {
    Path string
}
```

**Health check loop:**

```
Every interval:
1. Run health check with timeout
2. If fails:
   - Log failure
   - Increment consecutive failure count
   - If failures >= threshold → trigger restart (if configured)
3. If succeeds:
   - Reset consecutive failure count
```

### Platform Differences

**User/Group Handling:**

- Linux/macOS: Use `syscall.Credential` to set UID/GID
- Windows: Not supported, log warning

**File Paths:**

- Use `filepath.Join()` everywhere
- Expand `~` to user home directory
- Convert slashes appropriately per platform

**Shell Detection:**

- Linux/macOS: `/bin/sh`, `/bin/bash`, `/bin/zsh`
- Windows: `cmd.exe`, `powershell.exe`
- Auto-detect from shebang if present

---

## Output Formats

### Table (default)

```
NAME        STATUS     PID     UPTIME    RESTARTS
my-app      running    1234    2h 15m    0
database    running    1235    2h 15m    0
nginx       stopped    -       -         3
```

### JSON

```json
{
  "services": [
    {
      "name": "my-app",
      "status": "running",
      "pid": 1234,
      "uptime": "2h15m",
      "restart_count": 0
    }
  ]
}
```

### YAML

```yaml
services:
  - name: my-app
    status: running
    pid: 1234
    uptime: 2h15m
    restart_count: 0
```

---

## Error Handling

### Exit Codes

```
0  - Success
1  - General error
2  - Validation error
3  - Service not found
4  - Permission denied
5  - Already running/stopped
```

### Error Messages

**Format:** `Error: <context>: <specific error>`

```bash
# Good
Error: failed to start service 'my-app': command not found: /usr/local/bin/myapp

# Bad
Error: something went wrong
```

---

## Testing Strategy

### Unit Tests

- Service definition parsing
- Variable interpolation
- Restart logic and backoff calculations
- Health check implementations
- Dependency graph resolution
- bbolt state operations

### Integration Tests

- Mock `kardianos/service` for platform-independent tests
- Test service lifecycle: start → stop → restart
- Test log capture and rotation
- Test state persistence (bbolt)

### Platform Tests (CI Matrix)

- Linux (systemd)
- macOS (launchd)
- Windows (Windows Service Manager)
- Actual service registration and execution

---

## Dependencies

```go
// Core
"github.com/kardianos/service"      // Platform service abstraction

// CLI
"github.com/spf13/cobra"            // Command structure

// Config
"github.com/pelletier/go-toml/v2"   // TOML parsing

// Logging
"github.com/rs/zerolog"             // Structured logging
"gopkg.in/natefinch/lumberjack.v2"  // Log rotation

// Storage
"go.etcd.io/bbolt"                  // Embedded key-value store

// Utilities
"github.com/fatih/color"            // Colored output
```

---

## Open Questions

1. **State ownership:** Should servd maintain its own state or rely entirely on kardianos/service status?
2. **Log aggregation:** Should servd provide a unified log view across all services?
3. **Hot reload:** Watch service definition files for changes and auto-reload?
4. **Templates:** Provide built-in service templates (web-server, worker, cron, etc.)?
5. **Privilege escalation:** Handle sudo internally or require users to elevate manually?
6. **Inter-service communication:** Provide a simple IPC mechanism for services to communicate?

---

## Implementation Roadmap

### Phase 1: Core Foundation

- [x] Design specification
- [ ] CLI structure with cobra
- [ ] Service definition parsing (TOML)
- [ ] bbolt state schema
- [ ] Basic kardianos/service integration

### Phase 2: Service Management

- [ ] Service lifecycle: start/stop/restart
- [ ] Process supervision and monitoring
- [ ] Log capture and rotation
- [ ] Restart policies and backoff

### Phase 3: Advanced Features

- [ ] Health checks (HTTP/TCP/command/file)
- [ ] Dependency resolution
- [ ] Lifecycle hooks
- [ ] Variable interpolation

### Phase 4: Polish

- [ ] Structured output formats (JSON/YAML/etc.)
- [ ] Cross-platform testing
- [ ] Documentation and examples
- [ ] Service templates

---

## Usage Examples

### Example 1: Simple Go Web Server

```bash
# Create service definition
servd init web-server

# Edit (opens in $EDITOR)
servd edit web-server
```

```toml
[service]
name = "web-server"
type = "binary"

[execution]
command = "/usr/local/bin/myserver"
args = ["--port", "8080"]
working_dir = "/var/lib/myserver"

[restart]
policy = "always"

[health]
type = "http"
http_url = "http://localhost:8080/health"
interval = 30
```

```bash
# Install and start
servd install web-server
servd start web-server
servd status web-server
```

### Example 2: Backup Script

```bash
servd init backup-service --template shell-script
```

```toml
[service]
name = "backup-service"
type = "shell-script"

[execution]
command = "/opt/scripts/backup.sh"
shell = "/bin/bash"

[execution.env]
BACKUP_DIR = "/mnt/backups"
S3_BUCKET = "my-backups"

[restart]
policy = "never"

[hooks]
post_stop = "/opt/scripts/notify-backup-complete.sh"
```

### Example 3: servd as Daemon

```bash
# Create daemon definition
cat > ~/.config/servd/services/servd-daemon.toml <<EOF
[service]
name = "servd-daemon"
type = "daemon"
description = "servd service manager daemon"

[execution]
command = "/usr/local/bin/servd"
args = ["daemon"]
EOF

# Install as system service
sudo servd install servd-daemon
sudo servd start servd-daemon
sudo servd enable servd-daemon  # Start on boot

# Now servd runs as a daemon and manages all other services
servd list
```

---

## Design Rationale

### Why TOML over YAML/JSON?

- Clear, unambiguous syntax
- No indentation nightmares
- Better for configuration (vs data serialization)
- Native Go support with good libraries

### Why bbolt over SQLite?

- Pure Go (no CGO, smaller binary)
- Single file embedded database
- Atomic operations with ACID guarantees
- Perfect for key-value state storage
- Minimal dependencies

### Why kardianos/service?

- Battle-tested across platforms
- Handles systemd/launchd/Windows Service Manager complexity
- Active maintenance
- Clean abstraction

### Why no interactive prompts?

- Breaks automation (CI/CD, scripts)
- Not reproducible
- Forces explicit configuration
- Better for version control

---
