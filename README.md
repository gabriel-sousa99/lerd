# Lerd Oracle Edition

> Fork do [`lerd-env/lerd`](https://github.com/lerd-env/lerd) com **suporte a
> Oracle Database embutido em todas as imagens PHP** — Oracle Instant
> Client 21.18 (LTS) + `oci8` + memcached + amqp já compilados, prontos
> para PHP 5.6 → 8.5. No PHP 8.6, o `oci8` permanece habilitado:
> amqp e memcached não compilam contra ele. Drop-in replacement: todo
> comando `lerd` existente funciona igual.

> [!IMPORTANT]
> Este fork mantém o mesmo binário `lerd` (compatibilidade total) e
> aponta o auto-update para **este** repositório. Releases seguem o
> esquema `vX.Y.Z-oracle.N`.

[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)
[![Platform](https://img.shields.io/badge/platform-Linux%20%7C%20macOS%20%7C%20WSL2-lightgrey)]()
[![Docs](https://img.shields.io/badge/docs-lerd.sh-blue)](https://lerd.sh)
[![Reddit](https://img.shields.io/badge/Reddit-r%2Flerd-ff2d20?logo=reddit)](https://reddit.com/r/lerd)
[![Discord](https://img.shields.io/badge/Discord-Join-5865F2?logo=discord&logoColor=white)](https://discord.gg/5JK54s7xCC)

[![Fork base](https://img.shields.io/badge/forked%20from-lerd--env%2Flerd%20cb8867f55-blue)](https://github.com/lerd-env/lerd/commit/cb8867f55)
[![Oracle Instant Client](https://img.shields.io/badge/Oracle%20Instant%20Client-21.18-red)]()
[![PHP](https://img.shields.io/badge/PHP-5.6%20%E2%80%93%208.6-777BB4)]()

---

## Sumário

- [O que muda em relação ao upstream](#o-que-muda-em-relação-ao-upstream)
- [Abrangência](#abrangência)
- [Instalação](#instalação) · [WSL2](docs/wsl2.md)
- [Primeiro uso](#primeiro-uso)
- [Trabalhando com Oracle](#trabalhando-com-oracle)
- [Serviços](#serviços) · [Rebuild PHP](#rebuild-de-imagens-php) · [Atualização](#atualização) · [Desinstalação](#desinstalação)
- [Proxies para projetos não-PHP](#proxies-para-projetos-não-php)
- [Diagnóstico](#diagnóstico) · [Dashboard](docs/dashboard.md) · [Comandos](#lista-de-comandos-úteis)

---
## Built for PHP developers on Linux and macOS

Lerd is built for PHP developers who want frictionless local development, on a Linux desktop, a Mac, or Windows through WSL2: automatic `.test` domains, per-project PHP versions, one-click HTTPS, zero Docker. Works with Laravel, Symfony, WordPress, Drupal, Magento, CakePHP, Statamic, Yii, and any custom PHP framework.

<p align="center">
  <strong>Frameworks</strong><br>
  Detected when you link a project, with their workers, env wiring and health checks set up for you. Browse them in the <a href="https://github.com/lerd-env/frameworks">framework store</a>.<br><br>
  <a href="https://github.com/lerd-env/frameworks"><img src="https://raw.githubusercontent.com/lerd-env/frameworks/main/.github/logos.svg" width="760" alt="Frameworks in the Lerd framework store"></a>
</p>

<p align="center">
  <strong>Services</strong><br>
  Databases, caches, search engines, mail catchers and admin dashboards, one click to install and wired into your site's env. Browse them in the <a href="https://github.com/lerd-env/services">service store</a>.<br><br>
  <a href="https://github.com/lerd-env/services"><img src="https://raw.githubusercontent.com/lerd-env/services/main/.github/logos.svg" width="760" alt="Services in the Lerd service store"></a>
</p>

## Features

### Sites, domains and TLS

- 🌐 **Automatic `.test` domains.** One command gives a project a hostname and TLS that reissues before it expires, with no dnsmasq, no system resolver tweak and no sudo for the DNS bits. You can [opt out of lerd-managed DNS](https://lerd.sh/features/dns) for `*.localhost`, or toggle it later with `dns:enable` / `dns:disable` / `dns:repair`.

- 🔗 **Site groups.** Group related sites so a main site owns a base domain and the rest occupy its subdomains, with a shared or separate database per secondary.

- 🧱 **Node, Python, Rails and more.** `lerd init` recognises a Node, Python, Rails or Rack, Go or Rust project, runs its dev server on the host under lerd's supervision and serves it at a `.test` domain with HTTPS, services and worktrees included, or as a rootless container from a starter `Containerfile.lerd`.

- 🌳 **First-class git worktrees.** Auto-detected branch domains, per-worktree PHP and Node versions, a database picked from the branch's migrations when a script adds it, wildcard cert SANs and a per-branch Vite worker. New worktrees go inside the site or, with `worktree_location: sibling`, next to it, and a bare `git worktree add` from any tool is provisioned automatically, and the site header fetches, pulls, pushes and switches branches, offering the installs and migrations the move needs with the database snapshotted first. Uncommitted changes open in a diff editor that stages, commits and stashes.

- 🌍 **Share a site.** On your LAN with a stable port and a QR code, or publicly through ngrok, cloudflared, Expose, Pinggy, serveo, localhost.run or a tunnel service a plugin adds. Set a base domain once and every share keeps the same URL between runs, through a tunnel service or the reverse proxy you already run.

- 🎨 **Dev servers on the site's own domain.** A running Vite serves its assets and its hot-reload socket under the site's `.test` hostname instead of advertising `localhost:5173`, so a shared, LAN-opened or worktree page arrives styled. Nothing in the project is edited and nothing is declared per framework.

### PHP, Node and runtimes

- 🐘 **Per-project PHP version.** 8.1 to 8.6 and a frozen 7.4 / 8.0 legacy tier, switched with one click. Custom extensions and Alpine packages are declared once for every image lerd builds, and the ODBC stack ships in all of them.
- ⚡ **PHP on the host, on macOS**. A native runtime runs PHP-FPM, the CLI, composer and the workers on the host, removing the bind-mount boundary a Mac pays on every file PHP reads: a Laravel app with Horizon and Filament went from 62 requests per second to 238. With Homebrew, nginx moves to the host with it. Containers stay the default, and a first install asks which one you want.

- ⚡ **FrankenPHP runtime.** Per site, as an alternative to shared PHP-FPM, with Laravel Octane and Symfony Runtime worker mode.

- 📱 **NativePHP, desktop and mobile.** The Electron app runs as a host worker and the mobile build reaches an emulator, a simulator or a device. A command whose runtime cannot live in a container is declared as host-only, so `native:run` opens its window instead of dying in the PHP container.

- 📦 **Node.js isolation.** Node 22 or 24 per project, read from `.nvmrc`, `.node-version`, `mise.toml` or `.tool-versions`, through mise, or an nvm or fnm you already have, switchable from the dashboard, and kept on each major's newest patch with one click or `lerd node:update`. Or **bun** as the JS runtime on the host and, opt-in, inside the container.

- 🪄 **No per-framework setup.** Workers, env values and the nginx vhost are configured when you link a project. "Env" means whatever file your framework reads, a `.env`, `wp-config.php`, Magento's `env.php` or Drupal's `settings.php`, written in place, and the worker options you pick are committed to `.lerd.yaml`.

- 🧩 **Framework store.** Laravel, Lumen, Symfony, WordPress, Bedrock, Drupal, Magento, CakePHP, CodeIgniter, Statamic, Winter CMS, Tempest, TYPO3 and Yii, detected per major. Composer packages declare their own workers and the services they need, and a new definition arrives without a lerd release.

### Services and databases

- 🗄️ **One-click services.** MySQL, PostgreSQL, Redis, Meilisearch, RustFS, Mailpit, OpenSearch, Solr, Kafka, LocalStack and more from a store that updates without a lerd release. Admin dashboards open already logged in, and a service page suggests what works alongside it, like SpamAssassin for Mailpit.

- 🔗 **Database servers lerd doesn't run.** DBngin, a native MySQL or any MySQL, MariaDB or PostgreSQL server becomes a service, and a site pointed at it keeps snapshots, restore, import, export, browsing and worktree isolation, run through the machine's own clients.

- 🔌 **Host tools that reach the container.** `psql`, `mysql`, `pg_dump` and friends run on your host against lerd's engines with no client installed. An IDE's phpstan, php-cs-fixer or phpcs run through the same shims in the project's PHP container, and `lerd cpx` runs any Composer package's command.

- 🧷 **IDE database wiring** for JetBrains. A project gets one data source pointed at its own lerd database on the host port it actually answers on, written on link and refreshed as the project's database changes, leaving every data source lerd doesn't own untouched.

### Debugging and performance

- 🛰️ **Debug window.** Every `dump()` / `dd()`, SQL with N+1 and slow-query detection, mail, views, events, jobs and outgoing HTTP from any client on PHP 8.2+, per site and branch, in the dashboard, TUI, MCP and `lerd dump tail`. `ray()`, the app log, Sentry or Inspector exceptions, outgoing SMS and Slack messages and the errors a site's pages hit in the browser land there too, and any recent request opens on a timeline of everything it ran.

- 🔥 **[SPX](https://github.com/NoiseByNorthwest/php-spx) profiler** with one-click on/off. Every PHP-FPM request becomes a flame graph viewable in a same-origin Profiler view in the dashboard, with no FPM restart and no code changes, and `lerd profile run` profiles a one-shot artisan or CLI command.

- 📈 **Request timing analytics.** A durable per-site view of typical and p95 response times, throughput, error rate, and the slowest routes ranked by recent p95 with one-click profiling. Agents get the same signal over MCP with `route_timing` and `optimize_route`.

- 🧪 **Tinker tab.** An in-browser PHP REPL per site with project-aware autocomplete, hover and diagnostics powered by [phpantom_lsp](https://github.com/PHPantom-dev/phpantom_lsp), so your models and Builder chains resolve as you type. Works on Laravel, Symfony and any composer project.

- ✅ **Run the tests.** `lerd test` runs the test runner the framework store declares for the project, such as Pest or PHPUnit, and the MCP `test` tool lets an assistant do the same.

### Interfaces

- 🖥️ **Built-in Web UI.** Sites and services dashboards, live widgets and a Cmd+K palette, in seventeen languages and twelve themes, or your desktop's own colours on Omarchy, Noctalia, Plasma, GNOME, macOS and Windows, carried into every embedded admin dashboard. Screen reader friendly, with a streaming mode.

- ✨ **Start a project from the dashboard.** The `+` in Sites scaffolds a project from the framework store or links one you already have, asks what `lerd init` asks, then runs composer and the JS build in the modal. Close the tab mid-install and it picks back up.

- 📚 **The documentation, offline.** Every page ships inside the binary, searchable and rendered in the dashboard, so the one moment you most need the docs, a machine with no internet, is not the moment they stop working. `lerd man` reads the same pages in the terminal.

- 💻 **Terminal dashboard** (`lerd tui`). A btop-style TUI with live status, site detail pane, inline domain and version editing, shell drop-in, log tailing, and filter/sort, the same operations surface as the web UI, for tmux and SSH workflows.

- ✏️ **Edit config in the browser.** Per-site and global nginx, `php.ini` with the version's own file and the shared scope side by side, `.env` files, and database/service runtime tuning, each validated (`nginx -t` where it applies), with timestamped backups and one-click restore.

- 📋 **Live logs** for PHP-FPM, Queue, Schedule and Reverb, per site, rendered in the colour the tool actually emits (artisan, composer, vite, pest) and with a button that hands any log to a real terminal so a long tail survives closing the tab.

- 🔔 **Notifications** for the things worth interrupting you, delivered to open dashboards, to subscribed browsers over Web Push, or to your desktop's native notification daemon. Every one also lands in the dashboard's sidebar bell, kept by lerd itself, so what arrived while no dashboard was open is waiting there with an unread count.

- 🤖 **MCP server.** Let AI assistants (Claude Code, Cursor, JetBrains Junie, Codex CLI, Gemini CLI, GitHub Copilot, Google Antigravity, Windsurf, OpenCode) manage your environment directly, registered with one command or one switch in the dashboard, on Windows too. Claude Code on Linux, macOS or inside WSL also gets lerd's PHP language server for exact definitions and callers.

### Health and upkeep

- 🧰 **Environment doctor** (`lerd doctor`). Checks the host lerd itself depends on and repairs what it safely can with `--fix`: missing directories, linger, a missing PHP image, the DNS wiring. Anything needing sudo is printed as a command and never run for you, and `--dry-run` shows it first.

- 🩺 **Site doctor.** Framework-agnostic health checks (env drift, application key, composer and node state, security audits, database presence, PHP version range) plus extra checks for your framework, each with a one-click fix, from the web UI, the TUI, `lerd site:doctor` and MCP.

- ⚒️ **Worker self-heal.** Failed queue, schedule, horizon, reverb and stripe workers are surfaced everywhere (CLI, dashboard banner, TUI, MCP) and recovered with one click or `lerd worker heal`. A worker that keeps failing can be stopped from the same banner rather than restarted into the same wall.

- 💾 **Nothing destructive without a way back.** A `service remove --purge` or a `reinstall --reset-data` snapshots every database first, while the data is still where the engine expects it, so recovery is an ordinary `db:restore -A`. Each engine declares how long it gets to shut down.

- 💤 **Idle-suspend, on by default.** Activity-driven suspension of a site's workers (queue, schedule, horizon, reverb, stripe, Vite) after a configurable idle timeout, and opt-in of the services nothing is using, resumed on the next request, CLI command, MCP call or file save, with the request held rather than redirected while they wake and per-site pinning, a coffee cup marking what a pin keeps awake.

- 📶 **Nothing downloads behind your back.** Every command that can pull or rebuild an image names it and its size first, read from the registry manifest. The dashboard asks, an assistant over MCP has to come back with your answer, and `--no-pull`, `LERD_OFFLINE=1` and `lerd start --dry-run` cover a metered link.

- 📌 **Pinned host tools.** Composer, mise, the Laravel CLI and wp-cli are pinned behind a published manifest rather than whatever `releases/latest` served that day, so an upstream release cannot break a fresh install, and the System page applies each update on the card that flagged it.

- 👥 **One Linux machine, several users.** When another user's lerd holds the ports, install and start name that user, and `lerd multi-user enable` lets each user's lerd follow the screen, stepping aside when another desktop takes it and coming back with its own.

- 🔒 **Rootless and daemonless.** Podman-native, no Docker required, dual-stack IPv4 + IPv6.

## O que muda em relação ao upstream

> Recursos herdados do upstream (`lerd-env/lerd`), todos presentes nesta fork:
>
> - 🌐 **Domínios `.test` automáticos** com TLS em um comando, ou [desative o DNS gerenciado pelo lerd](https://lerd.sh/features/dns/) e use `*.localhost` (sem dnsmasq, sem mexer no resolver do sistema, sem sudo na parte de DNS); o DNS é ciente de VPN e re-sincroniza os resolvers dos containers em menos de um segundo quando um túnel conecta/desconecta
> - 🐘 **Versão de PHP por projeto** (8.1–8.6, mais uma faixa legacy congelada 7.4 / 8.0 para projetos em stack antigo), troca com um clique
> - ⚡ **Runtime FrankenPHP** por site como alternativa ao PHP-FPM compartilhado, com modo worker do Laravel Octane e Symfony Runtime
> - 📦 **Isolamento de Node.js** por projeto (Node 22, 24) pelo fnm embutido ou por um **nvm** que você já tenha, alternável pelo dashboard, ou **bun** como runtime JS no host e, opt-in, dentro do container
> - 🖥️ **Web UI embutida** com dashboard raiz, widgets ao vivo, command palette global (Cmd+K), instalar/remover versões de PHP e Node pela página System, e quatorze idiomas de dashboard
> - ✏️ **Edição de config no navegador** — nginx por site e global, `php.ini` por versão, arquivos `.env` e tuning de runtime de banco/serviço, cada um validado (`nginx -t` onde se aplica), com backups timestampados e restauração em um clique
> - 🧪 **Aba Tinker** — REPL PHP no navegador por site com autocomplete (models do projeto, helpers do composer, built-ins do PHP), checagem de sintaxe ao vivo (`php -l`) e árvore colapsável para a saída de `dump()`. Funciona em Laravel (`artisan tinker`), Symfony e qualquer projeto PHP baseado em composer
> - 🛰️ **Janela de Debug** que intercepta todo `dump()` / `dd()` e transmite para o dashboard, TUI (tecla `D`), MCP e `lerd dump tail`, escopado por site e por branch de worktree, deixando a resposta original limpa a menos que você ligue o passthrough. A mesma janela captura queries SQL com detecção de N+1 e slow-query, além de e-mails enviados, views renderizadas, eventos disparados, jobs enfileirados e HTTP de saída, tanto em Laravel quanto Symfony, com captura opcional (opt-in) da atividade dos workers de fila
> - 🔥 **Profiler SPX** com liga/desliga em um clique: toda requisição PHP-FPM vira um flame graph visível numa view Profiler same-origin no dashboard. Sem restart do FPM, sem mudar código, e `lerd profile run` perfila um comando artisan ou CLI pontual
> - 💻 **Dashboard no terminal** (`lerd tui`) — TUI estilo btop com status ao vivo, painel de detalhe do site, edição inline de domínio e versão, drop-in de shell, tail de logs e filtro/ordenação — a mesma superfície de operações da web UI, para fluxos com tmux e SSH
> - 🗄️ **Serviços em um clique**: MySQL, PostgreSQL, Redis, Meilisearch, RustFS, Mailpit, Gotenberg, Stripe Mock, Reverb e mais. Todo serviço padrão é um preset YAML que você pode atualizar, migrar, reverter ou reinstalar no lugar, incluindo um reinstall com reset de dados que recria automaticamente os bancos e buckets dos sites vinculados, além de snapshots de banco sob demanda (criar / listar / restaurar / apagar) via CLI, dashboard e MCP
> - 🌳 **Git worktrees de primeira classe** com domínios de branch auto-detectados, versões PHP/Node por worktree, isolamento opcional de banco por worktree (clone do main ou vazio), proxy LAN-share por worktree, templating de `env_overrides` no `.lerd.yaml` para apps multi-tenant, SANs de certificado wildcard automáticos para `*.branch.site.test`, um worker de dev server Vite embutido que roda no host por branch, e um modal no dashboard para adicionar e remover worktrees sem tocar na CLI
> - ⚒️ **Auto-recuperação de workers**: workers de queue, schedule, horizon, reverb e stripe que falharam aparecem em todo lugar (CLI, banner do dashboard, TUI, MCP) e são recuperados com um clique ou `lerd worker heal`, com auto-reload opt-in do Horizon (`horizon:listen`) para o dev pegar mudanças de código sem restart manual (alternável pelo dashboard)
> - 🌍 **Compartilhar um site** na LAN com porta estável e QR code, ou publicamente por ngrok, cloudflared, Expose, serveo ou localhost.run, pela CLI ou pelo menu de share do dashboard. Defina um domínio base no Cloudflare uma vez e todo share é servido em `<site>.<domínio>`, então um webhook ou callback OAuth mantém a URL entre execuções, e o ngrok roda da própria imagem publicada numa máquina que nunca o instalou
> - 🎨 **Dev server no domínio do próprio site**: um Vite rodando serve os assets e o socket de hot-reload sob o hostname do site em vez de anunciar `localhost:5173`, então uma página compartilhada, aberta pela LAN ou de worktree chega estilizada. Nada no projeto é editado e nada é declarado por framework
> - 🧷 **Wiring de banco na IDE** (JetBrains): o projeto ganha um data source apontando para o banco dele no lerd, na porta que realmente responde no host, escrito no link e atualizado conforme o banco muda, sem tocar em nenhum data source que não seja do lerd
> - 🗃️ **Entidades e ações declaradas no preset**: create, drop, export, import e snapshots saíram do Go e viraram declaração YAML, então o MongoDB ganha a aba Databases inteira e o RustFS lista seus buckets na mesma grade — um engine novo no store ganha essas operações sem release do binário
> - 📌 **Host tools fixados** (Composer, fnm, mkcert) atrás de um manifesto publicado em vez do que o `releases/latest` servir no dia, com a versão pendente no card do System como o botão que aplica a atualização
> - 📋 **Logs ao vivo** de PHP-FPM, Queue, Schedule, Reverb, por site
> - 🔒 **Rootless & daemonless** — Podman-native, sem Docker, dual-stack IPv4 + IPv6
> - 🤖 **Servidor MCP** — deixe assistentes de IA (Claude Code, Windsurf, Junie) gerenciarem seu ambiente diretamente
> - 🧩 **Framework store** — definições da comunidade para Laravel, Symfony, WordPress, Drupal, CakePHP, Statamic com auto-detecção versionada
> - ⚡ **Agnóstico de framework**: workers, setup de env e proxy nginx — guiados por definições YAML, não hardcoded
> - 🪟 **Windows via WSL2 (beta)** — `lerd wsl:setup` provisiona systemd, networking mirrored e os pré-requisitos; guia completo em [docs/wsl2.md](docs/wsl2.md)
> - 🧰 **`lerd init` semeia a partir de Herd, DDEV e Lando** e suporta um `.env.lerd_override` pessoal por projeto, para overrides que nunca tocam o `.env` versionado

Esta fork adiciona, por cima de tudo isso:

| Recurso                            | Upstream (lerd-env/lerd)       | Esta fork (gabriel-sousa99/lerd)                                    |
| ---------------------------------- | ---------------------------- | ------------------------------------------------------------------- |
| Driver Oracle (`oci8`)             | instalar manual              | **compilado em toda imagem** (`oci8` 2.0.12 → 3.4.1 por versão PHP) |
| Oracle Instant Client              | n/a                          | **21.18 LTS** em `/opt/oracle/instantclient`                        |
| `tnsnames.ora` / wallet Autonomous | n/a                          | **`$TNS_ADMIN` montado read-only** de `~/.config/lerd/oracle/network/admin` |
| `memcached` / `amqp`               | precisa `lerd php:ext`       | **pré-instaladas**                                                  |
| `openssh-client` no container      | ausente (composer ssh falha) | **instalado** + `$HOME/.ssh` montado em `/root/.ssh`                |
| Suporte PHP                        | 7.4 → 8.6                    | **5.6 → 8.6** (5.6 legacy com libresolv shim)                       |
| `lerd init`/`link` → Database      | sqlite / mysql / postgres    | **+ Oracle XE local ou Oracle externo**, escolhido no assistente    |
| DNS padrão                         | `lerd-dns` + `.test` (sudo)  | **off, `.localhost`** (sem sudo, RFC 6761)                          |
| Comandos destrutivos no dashboard  | um clique                    | **filtrados em 2 camadas** (lista + HTTP 403)                       |
| Comandos artisan customizados      | só os do framework           | **auto-discovery de `app/Console/Commands/*.php`**                  |
| Editor de `.env` no dashboard      | só leitura                   | **editável** (Save/Discard/Ctrl+S + backup auto)                    |
| Instalar versão PHP                | só CLI                       | **botão no dashboard + SSE logs ao vivo**                           |
| Service presets adicionais         | mysql/postgres/redis/…       | **+ `oracle-xe` + `typesense` + `typesense-dashboard`**             |
| Xdebug por padrão                  | `start_with_request=yes`     | **`=trigger`** (sem spam em CLI sem IDE)                            |
| Base da integração | `cb8867f55` (após `v1.40.0-beta.3`) | Oracle Edition |

### Extensões PHP nas imagens

**~32 extensões prontas** — cobre o ecossistema top-10 Laravel (Sanctum,
Horizon, Telescope, spatie/\*, Filament, Socialite, Livewire, Debugbar, Excel,
Dompdf) sem `lerd php:ext add`:

```
oci8        memcached  amqp        redis      imagick    mongodb
igbinary    pcov       xdebug      spx        opcache
curl        gd         intl        zip        pdo_mysql  pdo_pgsql
mysqli      soap       xsl         ldap       pcntl      exif
bcmath      mbstring   gmp         bz2        sysv*      sockets
calendar    dba        shmop       (+ tudo que o php:X.Y-fpm-alpine já traz)
```

Extras: `lerd php:ext add <nome>` (ou pelo dashboard) compila qualquer outra
extensão PECL/PHP por cima da imagem, com deps Alpine (`--apk-deps`).

> ⚠️ **PHP 5.6 (legacy)** vem sem `memcached`/`amqp`/`pcov`/`spx` (PECL atuais
> não compilam em 5.6). Tem oci8 2.0.12 + xdebug 2.5.5 + redis 4.3 + imagick +
> mongodb 1.7 — para apps Laravel 5.x legados que falam com Oracle.

---

## Abrangência

Nada aqui depende de Docker Desktop, banco externo ou pacote do sistema além de
`podman` + `mkcert` (HTTPS opcional) + `git`.

### Versões PHP

| Linha      | Versões         | Notas                                                                       |
| ---------- | --------------- | --------------------------------------------------------------------------- |
| Suportadas | 7.4 → 8.6       | Build próprio FPM (Alpine), com `oci8` específico por versão                |
| Legacy     | 5.6             | Build estendido com `libresolv` shim                                        |
| Sob demanda| qualquer        | `lerd php:install <X.Y>` puxa, builda quadlet, registra no `php:list`       |
| FrankenPHP | 8.2 / 8.3 / 8.4 | Runtime worker, via `.lerd.yaml: runtime: frankenphp`                       |

> Detecção por projeto: `.lerd.yaml: php_version` → `.php-version` →
> `composer.json: require.php` → `php.default_version`. Sempre clampada ao
> range do framework detectado.

### Serviços (21 presets)

Cada preset vira um container systemd user-unit (`lerd-<nome>.service`).

| Categoria        | Presets                                                                                          |
| ---------------- | ------------------------------------------------------------------------------------------------ |
| **Bancos**       | `mysql` (8.4), `mariadb` (11), `postgres` (16 + PostGIS), `mongo`, `oracle-xe` (21c XE, da fork) |
| **Cache / KV**   | `redis`, `memcached`                                                                              |
| **Search**       | `meilisearch`, `typesense`, `elasticsearch`                                                       |
| **Mensageria**   | `rabbitmq`                                                                                        |
| **Object store** | `rustfs` (S3-compatível)                                                                          |
| **Mail / PDF**   | `mailpit` (SMTP catcher + UI), `gotenberg`                                                        |
| **Testes**       | `selenium` (Dusk/Panther), `stripe-mock`                                                          |
| **Admin UI**     | `phpmyadmin`, `pgadmin`, `mongo-express`, `elasticvue`, `typesense-dashboard`                     |

```bash
lerd service list           # disponíveis vs instalados + versões
lerd service status         # estado runtime de todos
lerd service preset <nome>  # instala via wizard com seleção de versão
```

### Frameworks

Laravel e Symfony são built-in (detecção por `composer.json`/estrutura).
WordPress, Drupal, Statamic etc. via `lerd framework add` ou
`~/.config/lerd/frameworks/<nome>.yaml`. Cada framework define range de PHP, env
file, detecção de serviços, workers e comandos artisan.

### Dashboard

Editor de `.env` (sites + serviços), gerenciamento de extensões PHP, instalador
de versão PHP com SSE logs, comandos artisan auto-discovery, filtro de
destrutivos, "Abrir no editor", worktrees por branch e aba de Proxies.
Detalhes em **[docs/dashboard.md](docs/dashboard.md)**.

---

|                         | Lerd | Laravel Herd | Laragon | DDEV | Lando | Sail |
|-------------------------|------|--------------|---------|------|-------|------|
| Linux                   | ✅   | ❌           | ❌      | ✅   | ✅    | ✅   |
| macOS                   | ✅   | ✅           | ❌      | ✅   | ✅    | ✅   |
| Windows                 | ✅   | ✅           | ✅      | ✅   | ✅    | ✅   |
| Podman-native           | ✅   | ❌           | ❌      | 🟡   | ❌    | ❌   |
| Rootless                | ✅   | ✅           | ❌      | ❌   | ❌    | ❌   |
| Open source             | ✅   | ❌           | ❌      | ✅   | ✅    | ✅   |
| Free, no paid tier      | ✅   | ❌           | ❌      | ✅   | ✅    | ✅   |
| Zero per-project config | ✅   | ✅           | ✅      | ❌   | ❌    | ❌   |
| Git worktrees as sites  | ✅   | ✅           | ❌      | ❌   | ❌    | ❌   |
| Web UI                  | ✅   | ✅           | ❌      | ❌   | ❌    | ❌   |
| Terminal dashboard      | ✅   | ❌           | ❌      | ❌   | ❌    | ❌   |
| Profiler & debug window | ✅   | ✅           | ❌      | ❌   | ❌    | ❌   |
| MCP server              | ✅   | ✅           | ❌      | ❌   | ❌    | ❌   |
| Plugins                 | ✅   | ❌           | ❌      | ✅   | ✅    | ❌   |

|                      | Lerd | DDEV | Lando | Laravel Herd |
|----------------------|------|------|-------|--------------|
| Podman-native        | ✅   | 🟡   | ❌    | ❌           |
| Rootless             | ✅   | ❌   | ❌    | ✅           |
| Web UI               | ✅   | ❌   | ❌    | ✅           |
| Dashboard no terminal| ✅   | ❌   | ❌    | ❌           |
| Linux                | ✅   | ✅   | ✅    | ❌           |
| macOS                | ✅   | ✅   | ✅    | ✅           |
| Windows (WSL2)       | 🧪   | ✅   | ✅    | ✅           |
| Servidor MCP         | ✅   | ❌   | ❌    | ✅           |
| Livre & open source  | ✅   | ✅   | ✅    | ❌           |

🪟 On Windows, `Install-Lerd.exe` sets up WSL2, Lerd and the desktop app in one go, see the [Windows (WSL2) guide](https://lerd.sh/getting-started/wsl2). Laragon runs natively on Windows and has no Linux or macOS build, see [Laragon for Linux](https://lerd.sh/getting-started/laragon-linux) if that is what brought you here.

---

## Instalação

**Pré-requisitos:** Linux (Arch, Fedora/Nobara, Debian/Ubuntu, openSUSE) ou
macOS · **Podman 4+** (rootless, sem Docker) · `git`, `curl`/`wget`.

### Linux

```bash
curl -fsSL https://raw.githubusercontent.com/gabriel-sousa99/lerd/oracle-oci8-support/install.sh | bash
```

O script verifica `podman`/`git`/`mkcert`, baixa o binário para
`$HOME/.local/bin/lerd` e pergunta se quer DNS gerenciado — **padrão neste fork:
NÃO** → sites em `http://meusite.localhost/` (sem sudo, RFC 6761).

```bash
lerd about    # mostra a versão instalada da Lerd Oracle Edition
```

### macOS

O mesmo script: ele detecta o sistema e baixa o binário `darwin` da release do
fork, incluindo o `lerd-tray`. Não há tap do Homebrew para este fork — o tap
`lerd-env/lerd` instala o upstream, sem Oracle.

> [!TIP]
> No **WSL2** há premissas extras (systemd, networking mirrored, projetos no
> `$HOME`). Guia completo em **[docs/wsl2.md](docs/wsl2.md)**.

---

## Primeiro uso

```bash
cd ~/meu-projeto-laravel
lerd init     # wizard: PHP, Node, HTTPS, Database, serviços, workers
lerd open     # abre em http://meu-projeto-laravel.localhost
```

---

## Trabalhando com Oracle

```bash
# cliente Laravel
lerd composer require yajra/laravel-oci8
lerd php artisan vendor:publish --provider="Yajra\Oci8\Oci8ServiceProvider" --tag=oracle --force

# confirmar que oci8 carregou
lerd php -r 'var_dump(extension_loaded("oci8"));'   # bool(true)
lerd php --ri oci8 | head -6                         # OCI8 3.4.1 / IC 21.18
```

**Oracle XE 21 local** (validação sem o servidor corporativo) — use o preset
`lerd service preset oracle-xe`, ou manualmente:

```bash
podman run -d --name lerd-oracle-test -p 1521:1521 \
  -e ORACLE_PASSWORD=lerd -e ORACLE_DATABASE=LERDPDB \
  -e APP_USER=lerd_app -e APP_USER_PASSWORD=lerd \
  docker.io/gvenzl/oracle-xe:21-slim-faststart
# espere "DATABASE IS READY" (~30s), aponte o .env e: lerd php artisan migrate
```

**Charset / NLS_LANG:** o bloco `oracle:` aceita `charset:` opcional; quando
definido, `lerd env` escreve `DB_CHARSET` + `NLS_LANG`:

```yaml
oracle:
  host: oracle.example.com
  port: 1521
  service_name: PRODPDB
  username: app_user
  password: ${ORACLE_PASSWORD}   # use placeholder e set no shell
  charset: AL32UTF8              # ou WE8MSWIN1252, WE8ISO8859P15
```

### `tnsnames.ora` e wallet (Autonomous Database)

Banco corporativo raramente é endereçado por `host:port/service`: é endereçado
por **alias** do `tnsnames.ora`, e o Autonomous Database exige um **wallet**
baixado do console. O Instant Client procura os dois em `$TNS_ADMIN`, que nas
imagens do fork é `/opt/oracle/network/admin`, montado **read-only** a partir de:

```
~/.config/lerd/oracle/network/admin/
```

O diretório é criado no primeiro `lerd start` com modo `0700` (é credencial).
Largue os arquivos lá e reinicie o PHP:

```bash
# alias: copie o tnsnames.ora corporativo
cp /caminho/tnsnames.ora ~/.config/lerd/oracle/network/admin/

# Autonomous: descompacte o wallet inteiro (cwallet.sso, sqlnet.ora, tnsnames.ora…)
unzip Wallet_MEUDB.zip -d ~/.config/lerd/oracle/network/admin/

lerd restart
```

Depois use o **alias** onde iria o host, sem porta nem service name:

```yaml
oracle:
  host: MEUDB_high        # alias do tnsnames.ora / wallet
  username: app_user
  password: ${ORACLE_PASSWORD}
```

Conferir de dentro do container:

```bash
lerd php -r 'echo getenv("TNS_ADMIN"), PHP_EOL;'   # /opt/oracle/network/admin
lerd php -r 'var_dump(oci_connect("app_user", getenv("DB_PASSWORD"), "MEUDB_high") !== false);'
```

Nada disso entra na imagem nem no repositório: o wallet fica só no host, montado
somente-leitura, então um container não consegue reescrevê-lo.

---

## Serviços

```bash
lerd service start <nome>      # ex: lerd service start mysql
lerd service stop/restart <nome>
lerd service status            # lista todos com estado
lerd quit                      # para containers + UI + watcher + tray
```

Pausar um único site (mantém serviços): `lerd pause` / `lerd unpause` dentro do
projeto (o nginx vhost vira landing page).

## Rebuild de imagens PHP

```bash
lerd php:rebuild              # todas as versões instaladas
lerd php:rebuild 8.4          # só a 8.4
lerd php:rebuild --local      # do zero, sem pull do ghcr
lerd php:ext add pdo_dblib --apk-deps "freetds-dev"   # extensão por cima
```

### Windows

Download [`Install-Lerd.exe`](https://github.com/lerd-env/lerd-desktop/releases/latest/download/Install-Lerd.exe) and run it. The wizard sets up WSL2, the newest Ubuntu LTS with your Linux user, lerd and the Lerd desktop app, which holds the tray and notifications on Windows. Already running WSL? Install lerd inside your distro as on Linux, then run `lerd wsl:setup`. See the [Windows (WSL2) guide](https://lerd.sh/getting-started/wsl2) for every step.

> [!NOTE]
> Desde o merge com o upstream v1.30.1, o conjunto de extensões customizadas é
> **global** — vale para toda imagem PHP. `php:ext add` não recebe mais versão;
> a versão só decide qual imagem é reconstruída na hora.

> [!NOTE]
> O template Containerfile deste fork difere do upstream, então o SHA dos pulls
> não bate e o lerd cai no build local automaticamente — é o esperado, garante
> que Instant Client + oci8 + memcached + amqp fiquem na imagem.

## Atualização

```bash
lerd update                # último release em gabriel-sousa99/lerd
lerd update --beta         # pre-release, se houver
lerd update --rollback     # volta à versão anterior (backup automático)
```

Faz download + substituição atômica do binário, reaplica quadlets/DNS/sysctl e,
se a Containerfile mudou, roda `lerd php:rebuild`.
`lerd install` offers it too when it is missing, and remembers a no. Once it's installed, `lerd dashboard` opens the app instead of the browser.

## Code signing

Free code signing provided by [SignPath.io](https://about.signpath.io), certificate by [SignPath Foundation](https://signpath.org).

The macOS `lerd` and `lerd-tray` binaries are signed with the project's Developer ID and notarized by Apple. Lerd's application to the program is pending and Windows artifacts are not signed yet. See the [Code signing policy](CODE_SIGNING_POLICY.md).

## Quick Start

```bash
cd my-laravel-project
lerd link
# → https://my-laravel-project.test
lerd open           # the site in your browser
lerd code           # the project in your editor
```

Starting from nothing, `lerd new` asks which framework and which major from the store, and a starter where that major has some, such as Laravel with Filament or the official React, Vue or Livewire kits. It scaffolds the project and links the result, so you land on a served site rather than on three commands to type.

`lerd install` already starts everything for you on first run, so you can `lerd link` immediately. Day-to-day:
lerd-installer --uninstall   # remove binários, units systemd e ~/.config|cache|share/lerd
```

> [!CAUTION]
> Os dados dos serviços ficam em `~/.local/share/lerd/data/` e são apagados.
> Faça backup antes (`lerd db:export <site>`). Para limpar imagens podman:
> `podman images --filter "reference=lerd-*" -q | xargs podman rmi -f`.

---

## Proxies para projetos não-PHP

Para SPAs/dev servers (Vue, Quasar, Nuxt, Vite, SvelteKit) que rodam fora do
PHP, o lerd expõe um **proxy manual**: domínio local com HTTPS + WebSocket
fazendo reverse proxy para uma porta do host.

```bash
lerd proxy add app.localhost --port 9000                 # simples
lerd proxy add app.localhost --port 5173 --path ~/proj/app \
  --managed --cmd "npm run dev" --autostart              # lerd levanta o dev server
lerd proxy ls | rm <dom> | unsecure <dom> | start <dom> | logs <dom> -f
```

Há uma aba **Proxies** no dashboard com navegação em lista e detalhe, configuração
de aliases, upstream HTTP/HTTPS, health check, timeout, TLS, autostart e rotas
independentes. As abas de operação mostram alcance e latência do upstream,
tráfego, logs de proxies gerenciados, estado do Nginx, certificado e o vhost
gerado em modo somente leitura. O monitoramento ocorre apenas enquanto o detalhe
está aberto. Por baixo: `nginx proxy_pass` para
`host.containers.internal:<porta>`, HTTPS via `mkcert`, headers
`Upgrade`/`Connection` (Vite HMR/WS funcionam).

### Fullstack (SPA + API na mesma origem)

SPA + API normalmente viram dois domínios — origens diferentes, e como
`.localhost` é public-suffix o cookie de sessão não atravessa os hosts →
**sessão, CSRF e Sanctum quebram**. O modo **fullstack** serve ambos sob **uma
origem**, separados por **path**: cookie first-party, sem CORS.

```bash
# API por um site do lerd (fastcgi, sem porta) — ou --api-port 8000 (dev server externo)
lerd proxy add retencao.localhost --port 9000 --api-site retencao-api

# --path sincroniza a API-base do .env da SPA para a origem unificada
lerd proxy add retencao.localhost --port 9000 --api-site retencao-api \
  --path ~/projetos/retencao-spa
```

## Project repositories

Lerd is developed across these repositories in the [lerd-env](https://github.com/lerd-env) organization:

| Repository | Purpose |
|---|---|
| [lerd](https://github.com/lerd-env/lerd) | CLI, web UI, TUI, tray, MCP server and documentation |
| [lerd-desktop](https://github.com/lerd-env/lerd-desktop) | Desktop app and Windows installer |
| [frameworks](https://github.com/lerd-env/frameworks) | Framework definitions |
| [services](https://github.com/lerd-env/services) | Service presets |
| [plugins](https://github.com/lerd-env/plugins) | Approved plugin catalog |
| [php](https://github.com/lerd-env/php) | Static PHP builds for the native macOS runtime |
| [homebrew-lerd](https://github.com/lerd-env/homebrew-lerd), [lerd-deb](https://github.com/lerd-env/lerd-deb), [lerd-rpm](https://github.com/lerd-env/lerd-rpm), [lerd-nixos](https://github.com/lerd-env/lerd-nixos) | Packaging |
| [lerd-phpstorm](https://github.com/lerd-env/lerd-phpstorm), [lerd-omarchy-glance](https://github.com/lerd-env/lerd-omarchy-glance), [claude-plugins](https://github.com/lerd-env/claude-plugins) | Editor, desktop and AI integrations |
| [plugin-db-browser](https://github.com/lerd-env/plugin-db-browser), [plugin-sync](https://github.com/lerd-env/plugin-sync), [plugin-db-import-host](https://github.com/lerd-env/plugin-db-import-host), [plugin-sail](https://github.com/lerd-env/plugin-sail), [plugin-example](https://github.com/lerd-env/plugin-example) | Lerd plugins |
| [.github](https://github.com/lerd-env/.github) | Organization profile and community files |

The `lerd-windows` and `windows-installer` repositories are archived.

## Documentation

- Cada lado aponta para um **site do lerd** (fastcgi) **ou** uma **porta**.
  Defaults: SPA=porta, API=site.
- **Sync de `.env`** (idempotente, só chaves existentes): a API recebe
  `APP_URL`/`SESSION_DOMAIN`/`SANCTUM_STATEFUL_DOMAINS` no domínio unificado; com
  `--path`, a SPA recebe a API-base (`URL_API`/`VITE_API_URL`/`VITE_APP_API_URL`).
  Desvincular/remover reverte.
- Os defaults de rota cobrem fluxos SSO comuns
  (`401 → /redirect → /authenticate`). Rotas custom via `--api-path` (repetível).

No **dashboard**: toggle **Simples | Fullstack** com pickers, paths editáveis,
mapa de rotas ao vivo e bloco "Proxy fullstack" em cada site.

## Sponsors

Lerd is free and open source, kept going by the people and companies who sponsor it. [Become a sponsor](https://github.com/sponsors/geodro).

Using Lerd across a team? Commercial support is available, covering onboarding, priority fixes and help with your stack. Get in touch at [george@dumitres.co](mailto:george@dumitres.co).

### Companies

<a href="https://www.jetbrains.com/phpstorm/"><picture><source media="(prefers-color-scheme: dark)" srcset="https://raw.githubusercontent.com/lerd-env/lerd/main/docs/public/assets/sponsors/phpstorm-dark.svg"><img src="https://raw.githubusercontent.com/lerd-env/lerd/main/docs/public/assets/sponsors/phpstorm.svg" height="48" alt="JetBrains PhpStorm"></picture></a>

<a href="https://www.motional.io"><img src="https://avatars.githubusercontent.com/u/34476080?s=120&v=4" width="60" alt="Motional"></a>

### Backers

[Edward van Tonder](https://github.com/EA-Wardie) · [rolaca11](https://github.com/rolaca11) · [rais](https://github.com/raisilhamn) · [Anca Emcken](https://github.com/ancaemcken) · [Allen](https://github.com/yilanboy)

## Author

Lerd is built and maintained by [George Dumitrescu](https://github.com/geodro). Read why it exists on [lerd.sh/about](https://lerd.sh/about).

## Built on

## Diagnóstico

```bash
lerd doctor               # DNS, podman, certs, services, versão
lerd dns:check            # diagnóstico em camadas do resolver
lerd bug-report           # .tar.gz com tudo pra abrir issue
lerd logs <site|service>  # ex: lerd logs mysql
```

Guias por tópico em [`docs/DEBUG.md`](docs/DEBUG.md) — `502`/nginx, DNS,
podman/quadlet, Oracle (`ORA-*`), updates, workers, conflito de porta. Também no
dashboard em **System → Debug & Troubleshoot**.

---

## Lista de comandos úteis

| Comando                               | O que faz                                                               |
| ------------------------------------- | ----------------------------------------------------------------------- |
| `lerd init` / `link` / `unlink`       | Wizard `.lerd.yaml` / registra / remove o site                          |
| `lerd open` / `dashboard` / `tui`     | Navegador / painel web / painel terminal                                |
| `lerd php <args>`                     | Roda php no container (ex: `lerd php artisan tinker`)                    |
| `lerd composer <args>`                | Composer com binários `composer-global` no PATH                         |
| `lerd npm` / `npx <args>`             | Node do projeto via fnm                                                 |
| `lerd db:shell` / `:export` / `:import` | Shell / backup / restore do DB                                        |
| `lerd db:isolate`                     | DB próprio para o worktree atual                                        |
| `lerd horizon` / `queue` / `schedule` / `reverb` `:start`/`:stop` | Workers como serviço systemd               |
| `lerd secure` / `unsecure`            | Liga / desliga HTTPS via mkcert (+ reload do nginx)                     |
| `lerd lan` / `remote-control`         | Expõe sites no LAN / acesso ao dashboard via LAN                        |
| `lerd mcp:enable-global`              | Registra MCP server para Claude / IDE / agentes                         |
| `lerd php:install <ver>`              | **(fork)** Provisiona versão (5.6 → 8.6): build + quadlet + start       |
| `lerd php:rebuild [ver]`              | Reconstrói image FPM                                                    |
| `lerd php:ext add <ext> [ver]`        | Instala extensão via PECL + apk-deps                                    |
| `lerd php:ini <ver>`                  | Edita `98-user.ini` (com validação)                                     |
| `lerd service preset <name>`          | Instala um preset (ex: `oracle-xe`, `typesense`)                        |
| `lerd proxy add/ls/rm`                | Proxy manual para SPAs/dev servers (ver acima)                          |

Lista completa: `lerd --help`.

- [phpantom_lsp](https://github.com/PHPantom-dev/phpantom_lsp) - the PHP language server behind tinker autocomplete, diagnostics and semantic highlighting, and behind `lerd lsp` for AI agents
- [Monaco](https://github.com/microsoft/monaco-editor) - the editor engine for every in-browser editing surface
- [php-spx](https://github.com/NoiseByNorthwest/php-spx) - the profiler behind the SPX flame graphs
- [mkcert](https://github.com/FiloSottile/mkcert) - the local CA that backs `.test` HTTPS
- [fnm](https://github.com/Schniz/fnm) - the per-project Node version manager
- [Composer](https://getcomposer.org) - fetched on the host for dependency operations
- [Starship](https://starship.rs) - the prompt in the container shell drop-in
- [Simple Icons](https://simpleicons.org) - the service marks in the dashboard, CC0
---

## Compilando do código

```bash
git clone https://github.com/gabriel-sousa99/lerd.git
cd lerd
make build      # binário em build/lerd
make install    # copia para ~/.local/bin/
make test       # go test ./...
```

Requisitos: Go 1.25+, Node 22+, npm 10+.

---

## Créditos

- **Lerd** original — [George Dumitrescu](https://github.com/geodro)
- **Suporte Oracle** (este fork) — [Gabriel Sousa](https://github.com/gabriel-sousa99)

Licença: MIT (herdada do upstream — ver [`LICENSE`](LICENSE)).
