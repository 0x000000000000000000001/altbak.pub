<?php
// FP-style and imperative PHP FFI kernels for Array Indexing diagnostic.
$mode = $argv[1] ?? 'ffi';
$accesses = isset($argv[2]) ? (int) $argv[2] : (1 << 23);
$batches = isset($argv[3]) ? (int) $argv[3] : 10;
$seed = isset($argv[4]) ? (int) $argv[4] : 5;

if (!in_array($mode, ['ffi', 'fficc'], true) || $accesses < 16384 || $accesses > (1 << 23) || $batches < 3 || $seed < 0 || $seed > 1000) {
    fwrite(STDERR, "invalid mode, accesses, batches or seed\n");
    exit(1);
}

// FP-style PHP FFI: pure functional access/step helpers + trampoline-free TCO loop
function boxedReadsFFI(array $source, int $size, int $count, int $start): int {
    $unsafeIndex = static fn(array $arr) => static fn(int $i): int => $arr[$i];
    $nextIndex = static fn(int $sz) => static fn(int $i): int => ($i + 1 === $sz ? 0 : $i + 1);
    $addInt = static fn(int $a) => static fn(int $b): int => (($a + $b) << 32) >> 32;
    $rem = $count;
    $idx = $start;
    $acc = 0;
    $read = $unsafeIndex($source);
    $adv = $nextIndex($size);
    while ($rem !== 0) {
        $acc = $addInt($acc)($read($idx));
        $idx = $adv($idx);
        $rem = $addInt($rem)(-1);
    }
    return $acc;
}

// Imperative PHP FFI: direct tight loop
function boxedReadsFFICheatcode(array $source, int $size, int $count, int $start): int {
    $acc = 0;
    $idx = $start;
    for ($rem = $count; $rem > 0; $rem--) {
        $acc += $source[$idx];
        $idx++;
        if ($idx === $size) {
            $idx = 0;
        }
    }
    return (($acc << 32) >> 32);
}

$kernel = $mode === 'ffi' ? 'boxedReadsFFI' : 'boxedReadsFFICheatcode';
$sink = 0;
foreach ([16, 1024, 16384] as $size) {
    $source = [];
    $sumAll = 0;
    for ($i = 0; $i < $size; $i++) {
        $v = (($i * 17 + $seed * 31) % 251) + 1;
        $source[] = $v;
        $sumAll += $v;
    }
    $start = $seed % $size;
    $remSum = 0;
    $rem = $accesses % $size;
    for ($i = 0; $i < $rem; $i++) {
        $remSum += $source[($start + $i) % $size];
    }
    $expected = $sumAll * intdiv($accesses, $size) + $remSum;

    for ($warm = 0; $warm < 3; $warm++) {
        $sink = $kernel($source, $size, $accesses, $start);
        if ($sink !== $expected) {
            throw new \RuntimeException("warmup checksum mismatch: got {$sink}, expected {$expected}");
        }
    }
    $ns = [];
    for ($b = 0; $b < $batches; $b++) {
        $t0 = hrtime(true);
        $sink = $kernel($source, $size, $accesses, $start);
        $dt = hrtime(true) - $t0;
        if ($sink !== $expected || $dt <= 0) {
            throw new \RuntimeException("checksum mismatch: got {$sink}, expected {$expected}");
        }
        $ns[] = $dt / $accesses;
    }
    echo json_encode([
        'mode' => $mode,
        'size' => $size,
        'accesses' => $accesses,
        'seed' => $seed,
        'ns_per_access' => $ns,
        'checksum' => $sink,
    ]) . "\n";
}
