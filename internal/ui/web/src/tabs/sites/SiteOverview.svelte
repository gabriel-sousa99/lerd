<script lang="ts">
  import { scrollbarInPadding } from '$lib/scrollbarInPadding';
  import SiteControls from './SiteControls.svelte';
  import SiteServiceCard from './SiteServiceCard.svelte';
  import SiteSuggestedServiceCard from './SiteSuggestedServiceCard.svelte';
  import SiteRequestTiming from './SiteRequestTiming.svelte';
  import DetailButton from '$components/DetailButton.svelte';
  import { proxies } from '$stores/proxies';
  import { openProxyAddModal, openProxyEditModal } from '$stores/modals';
  import { suggestUnifiedDomain } from '$lib/fullstack';
  import type { SiteBuild } from '$lib/siteBuild';
  import PluginFrame from '$components/PluginFrame.svelte';
  import Icon from '$components/Icon.svelte';
  import { openSiteServiceLinkModal } from '$stores/modals';
  import { coreServices } from '$stores/services';
  import { plugins } from '$stores/plugins';
  import { activeWorktreeDomain, type Site } from '$stores/sites';
  import { m } from '../../paraglide/messages.js';

  interface Props {
    site: Site;
    activeWorktreeBranch?: string;
    instance?: string;
    build?: SiteBuild | null;
  }
  let { site, activeWorktreeBranch = '', instance = '', build = null }: Props = $props();

  const svcNames = $derived(site.services || []);

  // Fork addition: the fullstack proxy this site is the API of, if any. Lives
  // on the overview beside the runtime controls, which is where it sat before
  // upstream split SiteDetail's overview out into this component.
  const siteName = $derived(site.name ?? site.domain.replace(/\.localhost$/, ''));
  const boundProxy = $derived(
    $proxies.find((p) => p.site === siteName || (p.routes ?? []).some((r) => r.site === siteName))
  );
  const suggested = $derived(site.suggested_services || []);
  const declared = $derived(site.declared_services || []);

  const unused = $derived($coreServices.some((s) => !svcNames.includes(s.name)));

  // The cards plugins draw here, the ones switched on for this site. They come
  // with the site, so a switch made in another dashboard lands here too.
  const cards = $derived(
    (site.overview_cards ?? []).flatMap((name) => $plugins.filter((p) => p.name === name && p.overview_card))
  );
</script>

{#snippet sectionTitle(title: string)}
  <h3 class="mb-2.5 text-[11px] font-semibold uppercase tracking-wider text-gray-500 dark:text-gray-400">
    {title}
  </h3>
{/snippet}

<div class="flex-1 min-h-0 overflow-y-auto scrollbar-autohide p-4 space-y-4 @container" use:scrollbarInPadding={'y'}>
  <section>
    {@render sectionTitle(m.sites_overview_runtimeWorkers())}
    <SiteControls {site} {activeWorktreeBranch} {instance} {build} />
  </section>

  <section>
    {@render sectionTitle('Proxy fullstack')}
    {#if boundProxy}
      <div class="flex items-center justify-between gap-2">
        <span class="text-xs text-gray-600 dark:text-gray-300">
          API em
          <a
            href={`${boundProxy.secured ? 'https' : 'http'}://${boundProxy.domain}`}
            target="_blank"
            rel="noopener"
            class="font-mono text-lerd-red hover:underline">↗ {boundProxy.domain}</a
          >
          <span class="text-gray-400">· {(boundProxy.routes ?? []).map((r) => r.path).join(' ')}</span>
        </span>
        <DetailButton onclick={() => openProxyEditModal(boundProxy)}>Editar</DetailButton>
      </div>
    {:else}
      <div class="flex items-center justify-between gap-2">
        <span class="text-xs text-gray-500">Servir este site como API sob um domínio único com seu SPA.</span>
        <DetailButton
          tone="primary"
          onclick={() =>
            openProxyAddModal({ fullstack: true, apiSite: siteName, domain: suggestUnifiedDomain(siteName) })}
          >+ Criar proxy fullstack</DetailButton
        >
      </div>
    {/if}
  </section>

  <!-- An instance shares the main's services, so they show on the main alone. -->
  {#if !instance && (svcNames.length > 0 || suggested.length > 0 || unused)}
    <section>
      <div class="mb-2.5 flex items-center justify-between gap-3">
        <h3 class="text-[11px] font-semibold uppercase tracking-wider text-gray-500 dark:text-gray-400">
          {m.services_title()}
        </h3>
        {#if unused}
          <button
            type="button"
            onclick={() => openSiteServiceLinkModal({ domain: site.domain })}
            class="flex items-center gap-1 text-[11px] text-gray-500 dark:text-gray-400 hover:text-lerd-red transition-colors"
          >
            <Icon name="plus" class="w-3 h-3" />{m.sites_linkService_button()}
          </button>
        {/if}
      </div>
      <!-- The pane's width, not the window's: a tiled window with the sidebar open is narrow. -->
      <div class="grid grid-cols-2 @3xl:grid-cols-3 @5xl:grid-cols-4 gap-3">
        {#each svcNames as name (name)}
          <SiteServiceCard
            {name}
            database={site.db_database}
            domain={site.domain}
            site={site.name}
            declared={declared.includes(name)}
          />
        {/each}
        {#each suggested as suggestion (suggestion.name)}
          <SiteSuggestedServiceCard {suggestion} domain={site.domain} />
        {/each}
      </div>
    </section>
  {/if}

  {#each cards as p (p.name)}
    <section>
      {@render sectionTitle(p.overview_card!.title)}
      <div class="rounded-xl border border-gray-200/80 dark:border-lerd-border bg-white dark:bg-lerd-card overflow-hidden">
        <PluginFrame
          plugin={p.name}
          url={p.overview_card!.url}
          title={p.overview_card!.title}
          context={{ site: site.name ?? '', domain: activeWorktreeDomain(site, activeWorktreeBranch, instance), branch: activeWorktreeBranch, instance }}
          autoHeight
        />
      </div>
    </section>
  {/each}

  <SiteRequestTiming {site} {activeWorktreeBranch} {instance} />
</div>
