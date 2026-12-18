<script lang="ts">
  import DetailTabs, { type TabItem } from '$components/DetailTabs.svelte';
  import LogViewer from '$components/LogViewer.svelte';
  import PhpIniTab from './PhpIniTab.svelte';
  import PhpPortsTab from './PhpPortsTab.svelte';
  import PhpExtensionsTab from './PhpExtensionsTab.svelte';
  import { status } from '$stores/status';
  import { phpRuntime, loadPHPRuntime } from '$stores/phpRuntime';
  import { onMount } from 'svelte';
  import { m } from '../../paraglide/messages.js';

  interface Props {
    version: string;
  }
  let { version }: Props = $props();

  // The side panel that loads this on desktop is not mounted on mobile, where
  // an unloaded store reads as the container runtime and offers image actions
  // to an install that has no images.
  onMount(loadPHPRuntime);

  const fpm = $derived($status.php_fpms.find((f) => f.version === version));
  const running = $derived(Boolean(fpm?.running));
  const container = $derived('lerd-php' + version.replace('.', '') + '-fpm');
  // Under the native runtime the version's output comes from the launchd pool
  // on the host. Streaming the container instead reported it as not running,
  // which is true and useless: nothing has served from it since the switch.
  const logUnit = $derived(
    $phpRuntime === 'native' ? 'lerd-native-php' + version.replace('.', '') : container
  );
  const native = $derived($phpRuntime === 'native');

  type TabId = 'logs' | 'config' | 'ports' | 'extensions';
  let active = $state<TabId>('logs');
  const tabs = $derived<TabItem<TabId>[]>([
    { id: 'logs', label: m.services_tabs_logs(), hidden: !running },
    { id: 'config', label: m.system_php_iniTab() },
    // The ports are published on the FPM container's quadlet. A host pool
    // listens on the port its version owns and there is nothing to map, so the
    // tab would offer a setting that changes nothing.
    { id: 'ports', label: m.system_php_portsTab(), hidden: native },
    { id: 'extensions', label: m.system_php_extensionsTab() }
  ]);

  $effect(() => {
    if (active === 'ports' && native) active = 'config';
    if (active === 'logs' && !running) active = 'config';
  });

  // Log section tabs at the bottom of the panel.
  type LogTab = 'all' | 'errors';
  let logTab = $state<LogTab>('all');
  const logTabs: TabItem<LogTab>[] = [
    { id: 'all', label: m.system_php_logsAll() },
    { id: 'errors', label: m.system_php_logsErrors() }
  ];

  // Errors filter: any line that looks like a PHP runtime error / FPM
  // diagnostic. Matches both user-code errors emitted by the engine
  // (Fatal/Parse/Warning/Notice/Deprecated) and FPM's own diagnostics
  // (ERROR/ALERT/WARNING in square brackets, plus the "exception" keyword
  // Laravel and Monolog drop when forwarding handled exceptions to stderr).
  const errorLineRegex = /(PHP (Fatal|Parse|Warning|Notice|Deprecated|Recoverable)|\[(?:ERROR|ALERT|EMERGENCY|CRITICAL|WARNING)\]|Uncaught |Stack trace:|exception\s*"|"level":"(?:error|critical|alert|emergency)")/i;
  function isErrorLine(line: string): boolean {
    return errorLineRegex.test(line);
  }
  function highlightLogLine(line: string): string | null {
    if (/PHP (Fatal|Parse) error|Uncaught |\[(?:EMERGENCY|ALERT|CRITICAL)\]|"level":"(?:critical|alert|emergency)"/i.test(line)) {
      return 'text-red-600 dark:text-red-400';
    }
    if (/PHP (Warning|Recoverable)|\[ERROR\]|"level":"error"/i.test(line)) {
      return 'text-orange-600 dark:text-orange-400';
    }
    if (/PHP (Notice|Deprecated)|\[WARNING\]/i.test(line)) {
      return 'text-amber-600 dark:text-amber-400';
    }
    return null;
  }

  async function onSetDefault() {
    defaultBusy = true;
    try {
      await setDefaultPhp(version);
      await loadStatus();
    } finally {
      defaultBusy = false;
    }
  }

  // fpmAction = '' idle, 'starting' | 'stopping' while in flight. Used to
  // pick the toast message + the inline status badge under the toggle so
  // the user knows the request is being processed (the systemd unit may
  // take 1-2s to flip state on slow containers and the click feels dead
  // without feedback).
  let fpmAction = $state<'' | 'starting' | 'stopping'>('');
  let fpmActionError = $state('');

  async function onToggleFpm() {
    fpmBusy = true;
    fpmAction = running ? 'stopping' : 'starting';
    fpmActionError = '';
    try {
      const ok = await (running ? stopPhp(version) : startPhp(version));
      // loadStatus polls the snapshot endpoint until the running flag
      // actually changes, so the user sees the dot/pill flip after the
      // server confirms the unit transitioned.
      await loadStatus();
      if (!ok) {
        fpmActionError = fpmAction === 'starting'
          ? `Falha ao iniciar PHP ${version}-fpm (veja journalctl --user -u lerd-php${version.replace('.', '')}-fpm)`
          : `Falha ao parar PHP ${version}-fpm`;
      }
    } finally {
      fpmBusy = false;
      fpmAction = '';
    }
  }

  async function onToggleXdebug() {
    xdebugBusy = true;
    try {
      if (xdebugEnabled) {
        await xdebugOff(version);
      } else {
        await xdebugOn(version, xdebugMode);
      }
      await loadStatus();
    } finally {
      xdebugBusy = false;
    }
  }

  async function onSetXdebugMode(e: Event) {
    const mode = (e.target as HTMLSelectElement).value as XdebugMode;
    if (mode === xdebugMode) return;
    xdebugBusy = true;
    try {
      await xdebugOn(version, mode);
      await loadStatus();
    } finally {
      xdebugBusy = false;
    }
  }

  // Reads through to the registry, so it answers even when the cached digest is
  // hours old. The result goes to the toast surface rather than a line in the
  // action row, which would either push the controls out of line or sit on top
  // of whatever the tab below is showing. The badge follows from the status.
  async function runCheckUpdates() {
    checking = true;
    try {
      const res = await checkPhpUpdates(version);
      const label = 'PHP ' + version;
      if (!res.ok) {
        notifyLocalInfo('update_check', label, m.system_php_checkUpdatesFailed());
        return;
      }
      notifyLocalInfo(
        'update_check',
        label,
        res.status?.stale ? m.system_php_checkUpdatesFound() : m.system_php_checkUpdatesUpToDate()
      );
      await loadStatus();
    } finally {
      checking = false;
    }
  }

  // The shell runs in the host's terminal emulator, so the only thing the tab
  // can report is a launcher that never came up; the session itself lives out
  // there. A stopped container has nothing to exec into, hence the guard.
  async function openShell() {
    const res = await openPhpShell(version);
    if (!res.ok) {
      notifyLocalInfo('php_shell', 'PHP ' + version, res.error || m.common_failed());
    }
  }

  const versionBusy = $derived(fpmBusy || defaultBusy || checking);

  const rebuildAction = $derived<ButtonMenuAction>({
    id: 'rebuild',
    tone: baseUpdate ? 'success' : undefined,
    icon: rebuildIcon,
    label: baseUpdate ? m.system_php_rebuildUpdate() : m.system_php_rebuild(),
    title: baseUpdate ? m.system_php_baseUpdateHint() : m.system_php_rebuildHint(),
    onclick: async () => {
      if (await confirmPhpDownload(version)) openPhpRebuildModal(version);
    }
  });

  // Always clickable: it reads the pins past their cache and downloads only
  // when they moved, so it is the way to ask whether there is anything rather
  // than something that lights up once the answer is already known. A build
  // replaced without its version changing would otherwise be unreachable here.
  const updateAction = $derived<ButtonMenuAction>({
    id: 'update',
    tone: baseUpdate ? 'success' : undefined,
    icon: rebuildIcon,
    label: m.system_php_updateBuild(),
    title: m.system_php_updateBuildTitle(),
    onclick: () => openPhpRebuildModal(version)
  });

  const versionActions = $derived.by<ButtonMenuAction[]>(() => {
    if (native) {
      const nativeActs: ButtonMenuAction[] = [updateAction];
      if (!isDefault) {
        nativeActs.push({
          id: 'remove',
          tone: 'danger',
          icon: trashIcon,
          label: m.common_remove(),
          title: siteCount > 0 ? m.system_php_removeWarn({ count: siteCount }) : m.system_php_removeTitle(),
          onclick: () => openPhpRemoveModal({ version, siteCount })
        });
      }
      return nativeActs;
    }
    const acts: ButtonMenuAction[] = [];
    // Rebuild is only worth a button of its own when the base has actually
    // moved, the way an available service update is; with nothing to pick up it
    // stays in the menu rather than sitting there inviting a five-minute build.
    if (baseUpdate) {
      acts.push(rebuildAction);
    }
    const tail: ButtonMenuAction[] = [
      {
        id: 'shell',
        icon: terminalIcon,
        label: m.common_terminal(),
        title: m.system_php_shellTitle(),
        disabled: !running,
        onclick: openShell
      },
      {
        id: 'check-updates',
        icon: checkUpdatesIcon,
        label: checking ? m.services_checkUpdatesChecking() : m.system_php_checkUpdates(),
        title: m.system_php_checkUpdatesTitle(),
        disabled: checking,
        onclick: runCheckUpdates
      }
    ];
    if (!baseUpdate) {
      tail.push(rebuildAction);
    }
    if (isDefault) {
      return [...acts, ...tail];
    }
    if (running) {
      acts.push({
        id: 'stop',
        icon: stopIcon,
        label: m.common_stop(),
        title: siteCount > 0 ? m.system_php_stopWarn({ count: siteCount }) : m.system_php_stopTitle(),
        disabled: fpmBusy,
        onclick: onToggleFpm
      });
    } else {
      acts.push({
        id: 'start',
        tone: 'success',
        icon: startIcon,
        label: m.common_start(),
        title: m.system_php_startTitle(),
        disabled: fpmBusy,
        onclick: onToggleFpm
      });
    }
    acts.push({
      id: 'set-default',
      icon: starIcon,
      label: m.system_php_setDefault(),
      disabled: defaultBusy,
      onclick: onSetDefault
    });
    acts.push({
      id: 'remove',
      tone: 'danger',
      icon: trashIcon,
      label: m.common_remove(),
      title: siteCount > 0 ? m.system_php_removeWarn({ count: siteCount }) : m.system_php_removeTitle(),
      onclick: () => openPhpRemoveModal({ version, siteCount })
    });
    return [...acts, ...tail];
  });
</script>

<DetailTabs {tabs} {active} onchange={(id) => (active = id)} />
{#if active === 'logs' && running}
  <DetailTabs tabs={logTabs} active={logTab} onchange={(id) => (logTab = id)} />
  <LogViewer
    path={'/api/logs/' + logUnit}
    highlight={highlightLogLine}
    filter={logTab === 'errors' ? isErrorLine : undefined}
    emptyLabel={logTab === 'errors' ? m.system_php_logsErrorsEmpty() : undefined}
  />
{:else if active === 'config'}
  <PhpIniTab {version} />
{:else if active === 'ports'}
  <PhpPortsTab {version} />
{:else if active === 'extensions'}
  <PhpExtensionsTab {version} />
{/if}
