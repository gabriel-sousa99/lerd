<?php
// Always-mounted prepend, kept compatible with PHP 5.3.
// Already ran as the prepend, as on the profiler's own requests.
if (\function_exists('Lerd\\DumpBridge\\emit')) {
    return;
}
// env_provider output for this site (see `env_provider` in .lerd.yaml),
// kept on tmpfs by lerd so secrets never touch disk. Loaded before any
// framework boots; a variable the process already has is left alone.
// $_SERVER first: under FPM it is the per-request fastcgi param nginx sets
// for the vhost, never state a reused worker carries over.
$lerdSite = isset($_SERVER['LERD_SITE']) ? $_SERVER['LERD_SITE'] : \getenv('LERD_SITE');
if (\is_string($lerdSite) && $lerdSite !== '' && \preg_replace('/[A-Za-z0-9._-]/', '', $lerdSite) === '' && \strpos($lerdSite, '..') === false) {
    $lerdEnvDir = \get_cfg_var('lerd.provided_env_dir');
    if (!\is_string($lerdEnvDir) || $lerdEnvDir === '') {
        $lerdEnvDir = '/run/lerd/env';
    }
    // An instance has a file of its own per checkout, site@instance[@branch];
    // a name that is no instance or branch slug loads nothing at all.
    $lerdInstance = isset($_SERVER['LERD_INSTANCE']) ? $_SERVER['LERD_INSTANCE'] : \getenv('LERD_INSTANCE');
    $lerdBranch = isset($_SERVER['LERD_BRANCH']) ? $_SERVER['LERD_BRANCH'] : \getenv('LERD_BRANCH');
    // The test command typed in an instance's shell runs as none, as lerd's
    // own does, so a suite never reaches an instance's database.
    $lerdTest = \PHP_SAPI === 'cli' ? (string) \getenv('LERD_TEST_COMMAND') : '';
    if ($lerdTest !== '' && isset($_SERVER['argv']) && \strpos(\implode(' ', $_SERVER['argv']).' ', $lerdTest.' ') === 0) {
        $lerdInstance = '';
        \putenv('LERD_INSTANCE');
        unset($_SERVER['LERD_INSTANCE'], $_ENV['LERD_INSTANCE']);
    }
    $lerdEnvFile = $lerdEnvDir.'/'.$lerdSite.'.env';
    if (\is_string($lerdInstance) && $lerdInstance !== '') {
        $lerdBranch = \is_string($lerdBranch) && $lerdBranch !== '' ? $lerdBranch : null;
        $lerdEnvFile = \preg_match('/\A[a-z0-9-]+\z/', $lerdInstance) && ($lerdBranch === null || \preg_match('/\A[a-z0-9-]+\z/', $lerdBranch))
            ? $lerdEnvDir.'/'.$lerdSite.'@'.$lerdInstance.($lerdBranch === null ? '' : '@'.$lerdBranch).'.env' : '';
    }
    // Most sites have no provided env. Checking first keeps even a suppressed
    // warning out of error_get_last(), which Slim and ExpressionEngine report.
    $lerdEnv = $lerdEnvFile !== '' && \is_file($lerdEnvFile) ? @\file_get_contents($lerdEnvFile) : false;
    $lerdAllowed = false;
    if (\is_string($lerdEnv)) {
        // The file names the directories it belongs to; a script outside
        // them gets nothing, so a wrong LERD_SITE cannot leak another site's.
        $lerdScript = isset($_SERVER['SCRIPT_FILENAME']) ? @\realpath($_SERVER['SCRIPT_FILENAME']) : false;
        // lerd's own CLI tools (its wp-cli phar) sit outside every project,
        // so for those, and no other script, the cwd stands in.
        $lerdCwd = \PHP_SAPI === 'cli' ? @\realpath(\getcwd()) : false;
        $lerdInRoot = false;
        $lerdIsTool = false;
        // The header lerd writes comes first; such lines further down are
        // provider output and widen nothing.
        \preg_match('/\A(?:#lerd-(?:root|tools)=[^\r\n]*\r?\n)*/', $lerdEnv, $lerdHead);
        foreach (\preg_split('/\r?\n/', $lerdHead[0]) as $lerdLine) {
            $root = \rtrim((string) \substr($lerdLine, (int) \strpos($lerdLine, '=') + 1), '/');
            if (\strpos($lerdLine, '#lerd-tools=') === 0) {
                if ($root !== '' && \is_string($lerdScript) && \strpos($lerdScript, $root.'/') === 0) {
                    $lerdIsTool = true;
                }
                continue;
            }
            if ($root !== '' && \is_string($lerdScript) && \strpos($lerdScript, $root.'/') === 0) {
                $lerdAllowed = true;
            }
            if ($root !== '' && \is_string($lerdCwd) && \strpos($lerdCwd.'/', $root.'/') === 0) {
                $lerdInRoot = true;
            }
        }
        $lerdAllowed = $lerdAllowed || ($lerdIsTool && $lerdInRoot);
        // Quoted values may span lines (PEM keys); unquoted ones end at
        // the line and drop a ` # comment`. Names may hold dots, as
        // CodeIgniter's database.default.database does.
        $lerdPairs = array();
        \preg_match_all('/^[ \t]*(?:export[ \t]+)?([A-Za-z_][A-Za-z0-9_.]*)[ \t]*=[ \t]*("(?:[^"\\\\]|\\\\.)*"|\'[^\']*\'|[^\r\n]*)/m', $lerdEnv, $lerdMatches, \PREG_SET_ORDER);
        foreach ($lerdMatches as $lerdMatch) {
            $v = $lerdMatch[2];
            $q = $v === '' ? '' : $v[0];
            if ($q === '"' && \strlen($v) > 1 && \substr($v, -1) === '"') {
                $v = \strtr(\substr($v, 1, -1), array('\\n' => "\n", '\\"' => '"', '\\\\' => '\\'));
            } elseif ($q === "'" && \strlen($v) > 1 && \substr($v, -1) === "'") {
                $v = \substr($v, 1, -1);
            } else {
                $v = \trim(\preg_replace('/(?:^|[ \t]+)#.*$/', '', $v));
            }
            $lerdPairs[$lerdMatch[1]] = $v;
        }
        if ($lerdAllowed) {
            foreach ($lerdPairs as $k => $v) {
                if (\getenv($k) !== false || isset($_SERVER[$k])) {
                    continue;
                }
                \putenv($k.'='.$v);
                $_ENV[$k] = $v;
                $_SERVER[$k] = $v;
            }
        }
    }
    // Run as no instance, it would reach the checkout's own database, so it
    // stops, as Site.ResolveInstance refuses a console named no instance.
    if (\is_string($lerdInstance) && $lerdInstance !== '' && !$lerdAllowed) {
        throw new \RuntimeException('lerd: instance "'.$lerdInstance.'" has no values for '.(\is_string($lerdBranch) ? 'worktree "'.$lerdBranch.'"' : 'this checkout').' of site "'.$lerdSite.'"; run `lerd env` in it');
    }
    unset($lerdEnvDir, $lerdTest, $lerdInstance, $lerdBranch, $lerdEnvFile, $lerdEnv, $lerdScript, $lerdCwd, $lerdInRoot, $lerdIsTool, $lerdAllowed, $lerdHead, $lerdPairs, $lerdMatches, $lerdMatch, $lerdLine, $root, $k, $v, $q);
}
unset($lerdSite);

// Where the bridge's own assets live. The container mounts them at a fixed
// path; a PHP running on the host has no such directory, so the location is
// read from the ini and only falls back to the container path. get_cfg_var
// rather than ini_get: the directive belongs to no extension, and ini_get
// returns false for those.
$lerdAssets = \get_cfg_var('lerd.assets_dir');
if (!\is_string($lerdAssets) || $lerdAssets === '') {
    $lerdAssets = '/usr/local/etc/lerd';
}
// Fast no-op when the toggle file is absent. One stat() per request in the
// disabled case; the return stops the whole prepend so nothing below loads.
if (!@file_exists($lerdAssets.'/enabled.flag')) {
    return;
}
if (PHP_VERSION_ID < 70200) {
    return;
}
$lerdBridgeImpl = $lerdAssets . '/dump-bridge-impl.php';
if (is_file($lerdBridgeImpl)) {
    include $lerdBridgeImpl;
}
unset($lerdBridgeImpl);
