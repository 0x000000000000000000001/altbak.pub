<?php
// Timing/input harness only: both indexed-read loops come from ArrayIndexing.purs.
require_once __DIR__ . '/output/runtime.php';
require_once __DIR__ . '/output/Test.ArrayIndexing/index.php';

$accesses = isset($argv[1]) ? (int) $argv[1] : (1 << 23);
$batches = isset($argv[2]) ? (int) $argv[2] : 10;
$seed = isset($argv[3]) ? (int) $argv[3] : 5;

if ($accesses < 16384 || $accesses > (1 << 23) || $batches < 3 || $seed < 0 || $seed > 1000) {
    fwrite(STDERR, "invalid accesses, batches or seed\n");
    exit(1);
}

$nativeReads = $GLOBALS['Test_ArrayIndexing_nativeReads'];
$boxedReads = $GLOBALS['Test_ArrayIndexing_boxedReads'];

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

    foreach ([['native', $nativeReads], ['boxed', $boxedReads]] as [$representation, $kernel]) {
        for ($warm = 0; $warm < 3; $warm++) {
            $sink = $kernel($source, $size, $accesses, $start);
            if ($sink !== $expected) {
                throw new \RuntimeException("warm-up checksum mismatch: got {$sink}, expected {$expected}");
            }
        }
        $nanoseconds = [];
        for ($batch = 0; $batch < $batches; $batch++) {
            $begin = hrtime(true);
            $sink = $kernel($source, $size, $accesses, $start);
            $elapsed = hrtime(true) - $begin;
            if ($sink !== $expected || $elapsed <= 0) {
                throw new \RuntimeException("invalid measured result: got {$sink}, expected {$expected}");
            }
            $nanoseconds[] = $elapsed / $accesses;
        }
        echo json_encode([
            'runtime' => 'php',
            'representation' => $representation,
            'size' => $size,
            'accesses' => $accesses,
            'seed' => $seed,
            'checksum' => $sink,
            'warmups' => 3,
            'ns_per_access' => $nanoseconds,
            'bytes_per_access' => null,
        ]) . "\n";
    }
}
