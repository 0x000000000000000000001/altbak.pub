<?php
// FP-style and imperative PHP FFI benchmarks for JSON Decoding diagnostic.
// Mirrors var/benchmark/json-dec-remaining-20261128/js_dec.mjs exactly.

$mode = $argv[1] ?? 'ffi';
if (!in_array($mode, ['ffi', 'fficc'], true)) {
    fwrite(STDERR, "Usage: php php_dec.php <ffi|fficc>\n");
    exit(1);
}

function canonical($value) {
    if (is_array($value)) {
        $out = [];
        foreach ($value as $item) {
            $out[] = canonical($item);
        }
        return $out;
    }
    if ($value instanceof \stdClass) {
        $arr = (array) $value;
        ksort($arr, SORT_STRING);
        $obj = new \stdClass();
        foreach ($arr as $k => $v) {
            $obj->$k = canonical($v);
        }
        return $obj;
    }
    return $value;
}

function hashObj($value): string {
    $json = json_encode(canonical($value), JSON_UNESCAPED_UNICODE | JSON_UNESCAPED_SLASHES);
    $json = str_replace(
        ['<', '>', '&', "\xe2\x80\xa8", "\xe2\x80\xa9"],
        ['\\u003c', '\\u003e', '\\u0026', '\\u2028', '\\u2029'],
        $json
    );
    return hash('sha256', $json);
}

function isInt32($v): bool {
    if (is_int($v)) {
        return $v >= -2147483648 && $v <= 2147483647;
    }
    if (is_float($v) && is_finite($v) && floor($v) === $v) {
        return $v >= -2147483648.0 && $v <= 2147483647.0;
    }
    return false;
}

function isNum($v): bool {
    return is_int($v) || (is_float($v) && is_finite($v));
}

// --- FP-style PHP FFI: Either combinators, immutable objects, functional helpers ---
$ok = static fn($value): array => ['ok' => true, 'value' => $value];
$err = static fn(string $msg): array => ['ok' => false, 'error' => $msg];
$bind = static fn(array $r, callable $f): array => $r['ok'] ? $f($r['value']) : $r;
$mapRes = static fn(array $r, callable $f): array => $r['ok'] ? ['ok' => true, 'value' => $f($r['value'])] : $r;

$traverseArr = static function ($xs, callable $f) use ($ok, $err): array {
    if (!is_array($xs)) return $err('Array');
    $out = [];
    foreach ($xs as $item) {
        $r = $f($item);
        if (!$r['ok']) return $r;
        $out[] = $r['value'];
    }
    return $ok($out);
};

$req = static fn(\stdClass $o, string $k, callable $f): array =>
    property_exists($o, $k) ? $f($o->$k) : $err('Missing ' . $k);
$opt = static fn(\stdClass $o, string $k, callable $f): array =>
    (!property_exists($o, $k) || $o->$k === null) ? $ok(null) : $f($o->$k);

$dStr = static fn($v): array => is_string($v) ? $ok($v) : $err('String');
$dNum = static fn($v): array => isNum($v) ? $ok($v) : $err('Number');
$dBool = static fn($v): array => is_bool($v) ? $ok($v) : $err('Boolean');
$dInt = static fn($v): array => isInt32($v) ? $ok((int) $v) : $err('Int');

$dProfileFP = static fn($v): array => !($v instanceof \stdClass) ? $err('Object') :
    $bind($req($v, 'city', $dStr), static fn($city) =>
    $bind($opt($v, 'note', $dStr), static fn($note) =>
    $mapRes($req($v, 'scores', static fn($xs) => $traverseArr($xs, $dNum)), static fn($scores) =>
        (object) ['city' => $city, 'note' => $note, 'scores' => $scores])));

$dUserFP = static fn($v): array => !($v instanceof \stdClass) ? $err('Object') :
    $bind($req($v, 'id', $dInt), static fn($id) =>
    $bind($req($v, 'name', $dStr), static fn($name) =>
    $bind($req($v, 'active', $dBool), static fn($active) =>
    $bind($opt($v, 'profile', $dProfileFP), static fn($profile) =>
    $mapRes($req($v, 'tags', static fn($xs) => $traverseArr($xs, $dStr)), static fn($tags) =>
        (object) ['id' => $id, 'name' => $name, 'active' => $active, 'profile' => $profile, 'tags' => $tags])))));

$dItemFP = static fn($v): array => !($v instanceof \stdClass) ? $err('Object') :
    $bind($req($v, 'sku', $dStr), static fn($sku) =>
    $bind($req($v, 'quantity', $dInt), static fn($quantity) =>
    $mapRes($req($v, 'price', $dNum), static fn($price) =>
        (object) ['sku' => $sku, 'quantity' => $quantity, 'price' => $price])));

$dEventFP = static fn($v): array => !($v instanceof \stdClass) ? $err('Object') :
    $bind($req($v, 'tag', $dStr), static function ($tag) use ($v, $bind, $mapRes, $req, $opt, $traverseArr, $dStr, $dInt, $dItemFP, $err) {
        if ($tag === 'view') {
            return $bind($req($v, 'path', $dStr), static fn($path) =>
                $mapRes($opt($v, 'duration', $dInt), static fn($duration) =>
                    (object) ['tag' => 'view', 'path' => $path, 'duration' => $duration]));
        }
        if ($tag === 'purchase') {
            return $bind($req($v, 'orderId', $dInt), static fn($orderId) =>
                $mapRes($req($v, 'items', static fn($xs) => $traverseArr($xs, $dItemFP)), static fn($items) =>
                    (object) ['tag' => 'purchase', 'orderId' => $orderId, 'items' => $items]));
        }
        return $err('Event tag');
    });

$dPayloadFP = static fn($v): array => !($v instanceof \stdClass) ? $err('Object') :
    $bind($req($v, 'version', $dInt), static fn($version) =>
    $bind($opt($v, 'next', $dStr), static fn($next) =>
    $bind($req($v, 'users', static fn($xs) => $traverseArr($xs, $dUserFP)), static fn($users) =>
    $mapRes($req($v, 'events', static fn($xs) => $traverseArr($xs, $dEventFP)), static fn($events) =>
        (object) ['version' => $version, 'next' => $next, 'users' => $users, 'events' => $events]))));

// --- Imperative PHP FFI: direct loops & direct field checks ---
function decodePayloadImp($v): ?\stdClass {
    if (!($v instanceof \stdClass)) return null;
    if (!property_exists($v, 'version') || !isInt32($v->version)) return null;
    $version = (int) $v->version;
    $next = null;
    if (property_exists($v, 'next') && $v->next !== null) {
        if (!is_string($v->next)) return null;
        $next = $v->next;
    }
    if (!property_exists($v, 'users') || !is_array($v->users)) return null;
    $users = [];
    foreach ($v->users as $u) {
        if (!($u instanceof \stdClass)) return null;
        if (!property_exists($u, 'id') || !isInt32($u->id)) return null;
        if (!property_exists($u, 'name') || !is_string($u->name)) return null;
        if (!property_exists($u, 'active') || !is_bool($u->active)) return null;
        $profile = null;
        if (property_exists($u, 'profile') && $u->profile !== null) {
            $p = $u->profile;
            if (!($p instanceof \stdClass) || !property_exists($p, 'city') || !is_string($p->city)) return null;
            $note = null;
            if (property_exists($p, 'note') && $p->note !== null) {
                if (!is_string($p->note)) return null;
                $note = $p->note;
            }
            if (!property_exists($p, 'scores') || !is_array($p->scores)) return null;
            $scores = [];
            foreach ($p->scores as $s) {
                if (!isNum($s)) return null;
                $scores[] = $s;
            }
            $profile = (object) ['city' => $p->city, 'note' => $note, 'scores' => $scores];
        }
        if (!property_exists($u, 'tags') || !is_array($u->tags)) return null;
        $tags = [];
        foreach ($u->tags as $t) {
            if (!is_string($t)) return null;
            $tags[] = $t;
        }
        $users[] = (object) ['id' => (int) $u->id, 'name' => $u->name, 'active' => $u->active, 'profile' => $profile, 'tags' => $tags];
    }
    if (!property_exists($v, 'events') || !is_array($v->events)) return null;
    $events = [];
    foreach ($v->events as $e) {
        if (!($e instanceof \stdClass) || !property_exists($e, 'tag') || !is_string($e->tag)) return null;
        if ($e->tag === 'view') {
            if (!property_exists($e, 'path') || !is_string($e->path)) return null;
            $duration = null;
            if (property_exists($e, 'duration') && $e->duration !== null) {
                if (!isInt32($e->duration)) return null;
                $duration = (int) $e->duration;
            }
            $events[] = (object) ['tag' => 'view', 'path' => $e->path, 'duration' => $duration];
        } elseif ($e->tag === 'purchase') {
            if (!property_exists($e, 'orderId') || !isInt32($e->orderId)) return null;
            if (!property_exists($e, 'items') || !is_array($e->items)) return null;
            $items = [];
            foreach ($e->items as $it) {
                if (!($it instanceof \stdClass) || !property_exists($it, 'sku') || !is_string($it->sku)) return null;
                if (!property_exists($it, 'quantity') || !isInt32($it->quantity)) return null;
                if (!property_exists($it, 'price') || !isNum($it->price)) return null;
                $items[] = (object) ['sku' => $it->sku, 'quantity' => (int) $it->quantity, 'price' => $it->price];
            }
            $events[] = (object) ['tag' => 'purchase', 'orderId' => (int) $e->orderId, 'items' => $items];
        } else {
            return null;
        }
    }
    return (object) ['version' => $version, 'next' => $next, 'users' => $users, 'events' => $events];
}

$decodeFn = $mode === 'ffi'
    ? static function ($j) use ($dPayloadFP) {
        $r = $dPayloadFP($j);
        return $r['ok'] ? $r['value'] : null;
    }
    : static fn($j) => decodePayloadImp($j);

$decodeText = static fn(string $txt) => $decodeFn(json_decode($txt));
$fp = static fn($val): string => $val === null ? '' : hashObj((object) ['value' => $val]);

$corpusPath = getenv('DIAG_CORPUS');
if ($corpusPath === false || $corpusPath === '') {
    throw new \RuntimeException('DIAG_CORPUS is required');
}
$files = json_decode(file_get_contents($corpusPath));
$texts = [];
$names = [];
$indices = [];
$parsed = [];
$expectedJSON = [];
$expectedAST = [];
foreach ($files as $i => $f) {
    $texts[] = $f->contents;
    $names[] = $f->name;
    if (!empty($f->benchmark)) {
        $indices[] = $i;
    }
    $p = json_decode($f->contents);
    $parsed[] = $p;
    $expectedJSON[] = hashObj($p);
    $expectedAST[] = $fp($decodeFn($p));
}

$sink = null;
$phases = [];
foreach (['parse', 'decode', 'combined'] as $phase) {
    $samples = [];
    for ($pass = 0; $pass < 7; $pass++) {
        $results = [];
        $start = hrtime(true);
        foreach ($indices as $slot => $i) {
            if ($phase === 'parse') {
                $r = json_decode($texts[$i]);
            } elseif ($phase === 'decode') {
                $r = $decodeFn($parsed[$i]);
            } else {
                $r = $decodeText($texts[$i]);
            }
            $results[$slot] = $r;
            $sink = $r;
        }
        $elapsed = (hrtime(true) - $start) / 1000.0;
        $fps = [];
        $exp = [];
        foreach ($indices as $slot => $i) {
            $fps[] = $phase === 'parse' ? hashObj($results[$slot]) : $fp($results[$slot]);
            $exp[] = $phase === 'parse' ? $expectedJSON[$i] : $expectedAST[$i];
        }
        if ($fps !== $exp) {
            throw new \RuntimeException('Unstable ' . $phase);
        }
        unset($results);
        if ($pass >= 2) {
            $samples[] = ['time_us' => $elapsed];
        }
    }
    $minTime = min(array_column($samples, 'time_us'));
    $phases[$phase] = ['samples' => $samples, 'time_us' => $minTime];
}

echo json_encode([
    'backend' => 'php-' . $mode,
    'modules' => count($files),
    'timed_cases' => count($indices),
    'names' => $names,
    'fingerprints' => $expectedAST,
    'json_fingerprints' => $expectedJSON,
    'phases' => $phases,
    'php' => PHP_VERSION,
]) . "\n";
