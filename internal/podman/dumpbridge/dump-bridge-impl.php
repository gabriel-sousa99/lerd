<?php
namespace {
    // The shared transport lives in the collector. Pull it in if some other
    // seam hasn't already; without it we can't ship, so stand down and let
    // Symfony's stock dump()/dd() stay in charge rather than half-capture.
    if (!\function_exists('Lerd\\Collector\\send')) {
        @include_once $lerdAssets.'/devtools-collector.php';
    }
    if (!\function_exists('Lerd\\Collector\\send')) {
        return;
    }
    // While capture is on, the response names the request its events were
    // grouped under, so nginx's access log and the browser can link to it.
    if (\PHP_SAPI !== 'cli' && \defined('LERD_DEVTOOLS_RID')) {
        if (!\headers_sent()) {
            \header('X-Lerd-Rid: '.\LERD_DEVTOOLS_RID);
        }
        \register_shutdown_function('Lerd\\Collector\\request_end');
        // The id goes on the SPX profile too, linking the request to its flame
        // graph. SPX segfaults FPM when this is called on a request it is not
        // profiling, so only when its cookie and key say it is.
        $lerdSpxKey = \ini_get('spx.http_key');
        if (\function_exists('spx_profiler_full_report_set_custom_metadata_str')
            && isset($_COOKIE['SPX_ENABLED'], $_COOKIE['SPX_KEY'])
            && $_COOKIE['SPX_ENABLED'] === '1'
            && \is_string($lerdSpxKey) && $lerdSpxKey !== '' && $_COOKIE['SPX_KEY'] === $lerdSpxKey
            && (!isset($_COOKIE['SPX_REPORT']) || $_COOKIE['SPX_REPORT'] === 'full')
            && (!isset($_COOKIE['SPX_AUTO_START']) || $_COOKIE['SPX_AUTO_START'] !== '0')) {
            \spx_profiler_full_report_set_custom_metadata_str('lerd-rid:'.\LERD_DEVTOOLS_RID);
        }
        unset($lerdSpxKey);
    }
}

namespace Lerd\DumpBridge {
    // Declared inside a block so PHP binds them at runtime: the profiler names
    // this file as its script on top of the prepend, and a second compile-time
    // declaration fatals before any guard could return.
    if (!\function_exists(__NAMESPACE__.'\\emit')) {
    // passthrough_enabled reports whether the dashboard capture should ALSO
    // emit the dump to the response via Symfony's stock VarDumper handler.
    // Default false (capture-only) — same behaviour as Herd's dumps window;
    // override per-install with `dumps.passthrough: true` in config.yaml or
    // via the LERD_DUMP_PASSTHROUGH env var.
    function passthrough_enabled(): bool
    {
        $env = getenv('LERD_DUMP_PASSTHROUGH');
        if ($env !== false && $env !== '') {
            return $env === '1' || strcasecmp($env, 'true') === 0;
        }
        $cfg = get_cfg_var('lerd.dump_passthrough');
        return is_string($cfg) && ($cfg === '1' || strcasecmp($cfg, 'true') === 0);
    }

    // emit ships one variable as a dump event. Rendering and transport both
    // live in the collector, so a dump() and a ray() land as the same text on
    // the same socket; this file only owns which calls get captured.
    function emit($var, ?string $label = null): void
    {
        \Lerd\Collector\send_dump($var, $label);
    }
    }
}

namespace {
    // Define dump()/dd() in auto_prepend_file before composer's var-dumper
    // functions.php gets a chance to. Both Symfony helpers are gated on
    // `if (!function_exists(...))`, so ours wins. With passthrough on we forward
    // through Symfony's VarDumper so existing display pipelines (Whoops,
    // Ignition) keep working in the response.
    if (!function_exists('dump')) {
        function dump(...$vars)
        {
            $passthrough = \Lerd\DumpBridge\passthrough_enabled();
            foreach ($vars as $label => $var) {
                \Lerd\DumpBridge\emit($var, is_string($label) ? $label : null);
                if ($passthrough && class_exists(\Symfony\Component\VarDumper\VarDumper::class)) {
                    \Symfony\Component\VarDumper\VarDumper::dump($var);
                }
            }
            if (count($vars) === 0) {
                return null;
            }
            if (count($vars) === 1) {
                return reset($vars);
            }
            return $vars;
        }
    }
    if (!function_exists('dd')) {
        function dd(...$vars)
        {
            dump(...$vars);
            exit(1);
        }
    }
}
