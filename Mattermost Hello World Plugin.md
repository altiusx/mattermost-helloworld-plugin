This guide walks you through building and running your first Mattermost plugin locally. By the end, you’ll have a plugin that:

- Registers a `/hello` slash command
- Responds with “Hello, World!” in the channel

-----

## Prerequisites

### 1. Install Go

```bash
brew install go

# Verify
go version  # should be 1.21+
```

### 2. Install Node.js via nvm

```bash
brew install nvm
nvm install 20
nvm use 20

# Verify
node -v
npm -v
```

### 3. Install Docker Desktop

Download from <https://www.docker.com/products/docker-desktop>

This is needed to run a local Mattermost server (since your cloud trial blocks custom plugin uploads).

-----

## Step 1: Run a Local Mattermost Server

There are two ways to run Mattermost locally. Pick one based on your needs.

-----

### Option A — Single container (quick and simple)

Best for: just trying things out, no data persistence needed.

```bash
docker run --name mattermost-dev \
  -p 8065:8065 \
  mattermost/mattermost-preview
```

Open <http://localhost:8065> in your browser.

**Create your account** — the first account created is automatically System Admin.

To stop:

```bash
docker stop mattermost-dev
```

To start again later:

```bash
docker start mattermost-dev
```

> ⚠️ Data does not persist if you remove the container (`docker rm mattermost-dev`). Fine for plugin dev, not for real use.

-----

### Option B — Official Docker setup (recommended, closer to production)

Best for: evaluating Mattermost as a real Skype replacement, persistent data, multi-user testing.

This spins up Mattermost + PostgreSQL + nginx as separate services.

```bash
# By default this clones into a folder named "docker" (after the repo name).
# You can rename it to anything by adding a name at the end, e.g.:
# git clone https://github.com/mattermost/docker mattermost-local
git clone https://github.com/mattermost/docker
cd docker
cp env.example .env  # copies the template config to .env (the file Docker Compose reads).
                     # For local dev, leave it as-is — the defaults work out of the box.
                     # Only edit .env if doing a real deployment (custom passwords, domain, etc.)

# Start all services
docker compose -f docker-compose.yml -f docker-compose.without-nginx.yml up -d
```

Open <http://localhost:8065> in your browser.

**Create your account** — the first account created is automatically System Admin.

To stop:

```bash
docker compose down
```

To start again later:

```bash
docker compose -f docker-compose.yml -f docker-compose.without-nginx.yml up -d
```

> Data persists in Docker volumes across restarts. Use `docker compose down -v` only if you want to wipe everything.

### ⚠️ Apple Silicon (M1/M2/M3) — ARM64 Error

If you see `no matching manifest for linux/arm64/v8`, the official Mattermost images are `amd64` only and have no native ARM64 build. Pick one of these fixes:

**Fix 1 — Force x86 emulation via Rosetta (recommended)**

Add this to your `.env` file:

```
DOCKER_DEFAULT_PLATFORM=linux/amd64
```

Then rerun the `docker compose up` command. Docker Desktop will emulate x86 — slightly slower but works fine for local dev.

**Fix 2 — Fall back to Option A (single container)**

The preview image has ARM64 support. If the above fix doesn’t work, just use Option A instead — it’s sufficient for plugin development.

-----

> **The rest of this guide uses Option B.** Both options expose Mattermost on `http://localhost:8065` so all subsequent steps are identical either way.

-----

## Step 2: Create Your Account

Go to `http://localhost:8065` in your browser. You’ll see the Mattermost Team Edition signup screen.

Fill in your **email**, **username**, and **password**, check the terms checkbox, and click **Create account**.

> ⚠️ The first account created is automatically System Admin. Use credentials you’ll remember — no need for a real email, something like `admin@local.com` works fine for local dev.

-----

## Step 3: Enable Plugin Uploads

In your local Mattermost, **Enable Plugin Uploads** is not a UI toggle — it needs to be set directly in `config.json`.

First, check where your config file is mounted:

```bash
cat .env | grep MATTERMOST_CONFIG_PATH
# Should output: MATTERMOST_CONFIG_PATH=./volumes/app/mattermost/config
```

Then edit the config file directly from your Mac (note: the `''` after `-i` is required on Mac):

```bash
sed -i '' 's/"EnableUploads": false/"EnableUploads": true/' ./volumes/app/mattermost/config/config.json
```

Then restart Mattermost to pick up the change:

```bash
docker compose restart mattermost
```

> ℹ️ The System Console → Plugin Management page will show an **Upload Plugin** button once this is enabled, confirming it worked.

-----

## Step 4: Get Your Admin Token

1. Click your **profile picture** → **Profile**
2. Go to **Security → Personal Access Tokens**
3. Click **Generate a Personal Access Token**
4. Give it a name (e.g. `dev-token`) and copy the token somewhere safe

> If Personal Access Tokens aren’t visible, go to System Console → Integrations → Integration Management → Enable Personal Access Tokens → true

Once generated, you’ll see something like this — save it somewhere safe (e.g. password manager, `.zshrc`):

```
Token Description: dev-token
Token ID:          <your-token-id>
Access Token:      <your-access-token>
```

> ⚠️ Never commit your actual token to a Git repo. Use the Access Token value for `MM_ADMIN_TOKEN` in the next steps.

-----

## Step 5: Clone the Starter Template

```bash
git clone https://github.com/mattermost/mattermost-plugin-starter-template hello-world-plugin
cd hello-world-plugin
```

Your project structure:

```
hello-world-plugin/
├── plugin.json          ← manifest: ID, name, version
├── server/
│   └── plugin.go        ← Go backend code (this is where we work)
├── webapp/
│   └── src/index.tsx    ← React frontend (we won't touch this for now)
└── Makefile             ← build + deploy scripts
```

-----

## Step 6: Update the Manifest

Open `plugin.json` and change only these three fields:

```json
"id": "com.yourname.hello-world",
"name": "Hello World Plugin",
"description": "My first Mattermost plugin.",
```

Leave everything else as-is — the default already has the right executables, webapp section, and settings schema.

The top of your `plugin.json` should end up looking like this:

```json
{
    "id": "com.yourname.hello-world",
    "name": "Hello World Plugin",
    "description": "My first Mattermost plugin.",
    "homepage_url": "https://github.com/mattermost/mattermost-plugin-starter-template",
    ...
}
```

-----

## Step 7: Write the Plugin Code

Open `server/plugin.go` and replace everything with:

```go
package main

import (
    "strings"
    "github.com/mattermost/mattermost/server/public/model"
    "github.com/mattermost/mattermost/server/public/plugin"
)

// HelloWorldPlugin is the main plugin struct.
// It embeds MattermostPlugin to get the API and Helpers fields automatically.
type HelloWorldPlugin struct {
    plugin.MattermostPlugin
}

// OnActivate is called when the plugin is enabled.
// We use it to register our slash command.
func (p *HelloWorldPlugin) OnActivate() error {
    return p.API.RegisterCommand(&model.Command{
        Trigger:          "hello",
        DisplayName:      "Hello World",
        Description:      "Responds with Hello, World!",
        AutoComplete:     true,
        AutoCompleteDesc: "Say hello",
    })
}

// ExecuteCommand is called whenever a user runs a slash command.
// We check if it's our /hello command and respond.
func (p *HelloWorldPlugin) ExecuteCommand(c *plugin.Context, args *model.CommandArgs) (*model.CommandResponse, *model.AppError) {
    if strings.TrimSpace(args.Command) == "/hello" {
        return &model.CommandResponse{
            ResponseType: model.CommandResponseTypeInChannel,
            Text:         "Hello, World! 👋",
        }, nil
    }

    return &model.CommandResponse{}, nil
}

func main() {
    plugin.ClientMain(&HelloWorldPlugin{})
}
```

### What each part does

|Part                   |What it does                                                                      |
|-----------------------|----------------------------------------------------------------------------------|
|`OnActivate()`         |Runs when plugin is enabled — registers the `/hello` command                      |
|`ExecuteCommand()`     |Fires when any slash command is used — we check for `/hello` and return a response|
|`ResponseTypeInChannel`|Makes the response visible to everyone in the channel (vs. just you)              |
|`plugin.ClientMain()`  |Required entrypoint — tells Mattermost this is a plugin process                   |

-----

## Step 8: Build and Deploy

Set your environment variables (run these in your terminal):

```bash
export MM_SERVICESETTINGS_SITEURL=http://localhost:8065
export MM_ADMIN_TOKEN=your-token-here
```

Then build and deploy:

```bash
make deploy
```

This single command:

1. Compiles the Go binary for your OS
2. Packages everything into a `.tar.gz`
3. Uploads it to your local Mattermost via the API
4. Activates it automatically

> If you see a `make: go: command not found` error, run `export PATH=$PATH:$(go env GOPATH)/bin` first.

-----

## Step 9: Enable the Plugin

1. Go to **System Console → Plugin Management**
2. Find **Hello World Plugin**
3. Click **Enable**

-----

## Step 10: Test It

Go to any channel in your local Mattermost and type:

```
/hello
```

You should see:

> Hello, World! 👋

-----

## Step 11: Making Changes (Dev Loop)

Every time you edit your code, just run:

```bash
make deploy
```

That’s your full dev loop — edit → deploy → test.

For faster iteration, you can use:

```bash
make watch
```

This watches for file changes and automatically rebuilds and redeploys.

-----

## Troubleshooting

**`make deploy` fails with 403**
→ Check your `MM_ADMIN_TOKEN` is correct and that Enable Plugin Uploads is set to `true` in `config.json`.

**Plugin uploads but doesn’t appear**
→ Go to System Console → Plugin Management and manually enable it.

**`/hello` command doesn’t appear**
→ Make sure the plugin status shows “Running” (green) in Plugin Management. If it shows an error, check the Mattermost server logs:

```bash
docker compose logs mattermost | tail -50
```

**Go module errors on build**
→ Run `go mod tidy` inside the `server/` directory first.

**`main redeclared` / `undefined: Plugin` build errors**
→ This happens when you replace `plugin.go` with the hello world code but leave the other starter template files (`api.go`, `configuration.go`, `job.go`, `main.go`) which all depend on the original `Plugin` struct. Fix by deleting the conflicting files:

```bash
cd server && rm -f api.go configuration.go job.go main.go
cd .. && make deploy
```

**`/hello` typed but no response — CORS error in logs**
→ Mattermost needs to know its own URL to validate browser requests. Fix by setting the Site URL in `config.json`:

```bash
sed -i '' 's/"SiteURL": ""/"SiteURL": "http:\/\/localhost:8065"/' ./volumes/app/mattermost/config/config.json
docker compose restart mattermost
```

**Plugin crashes when `/hello` is called — `plugin RPC connection is not responding`**
→ The plugin binary must match the architecture of the **Mattermost server process**, not your Mac. Since Mattermost runs inside a Docker container emulating `linux/amd64` via Rosetta, the plugin must also be `linux-amd64` — even on Apple Silicon. Make sure `plugin.json` declares `linux-amd64`:

```json
"server": {
    "executables": {
        "linux-amd64": "server/dist/plugin-linux-amd64"
    }
}
```

Then disable and redeploy:

```bash
./build/bin/pluginctl disable com.yourname.hello-world
make deploy
```

> ℹ️ The same applies to real on-prem servers — `linux-amd64` is correct for standard x86 server hardware. You’d only need `linux-arm64` if your server runs ARM (e.g. AWS Graviton).

**`failed to upload plugin bundle: Unable to restart plugin on upgrade`**
→ The plugin is still running and can’t be replaced. Disable it first, then redeploy:

```bash
./build/bin/pluginctl disable com.yourname.hello-world
make deploy
```

**`/hello` command appears in autocomplete but gives no response**
→ Mattermost appends a trailing space to `args.Command`, so `args.Command == "/hello"` never matches. Use `strings.TrimSpace()` instead and make sure to import `"strings"`:

```go
if strings.TrimSpace(args.Command) == "/hello" {
```

-----

## What’s Next

Now that you have the basics working, here are natural next steps:

- **Add more commands** — register multiple `Command` triggers in `OnActivate()`
- **Post as a bot** — use `p.API.CreatePost()` to proactively post messages
- **Add a frontend component** — register a channel header button in `webapp/src/index.tsx`
- **Call an external API** — make HTTP requests from `ExecuteCommand()` to your own backend
- **Store data** — use `p.API.KVSet()` / `p.API.KVGet()` for persistent plugin storage

-----

## Reference Links

- Starter template: <https://github.com/mattermost/mattermost-plugin-starter-template>
- Plugin API docs: <https://developers.mattermost.com/integrate/plugins/components/server/>
- All available hooks: <https://developers.mattermost.com/integrate/reference/server/server-reference/>
- Demo plugin (full examples): <https://github.com/mattermost/mattermost-plugin-demo>