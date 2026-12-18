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
