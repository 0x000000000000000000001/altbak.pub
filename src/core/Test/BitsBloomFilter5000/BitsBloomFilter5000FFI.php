<?php
// FP-style native PHP implementation; preparation is outside the timed action.

$makeAction = function ($size) {
    return function () use ($size) {
        $mod = function ($a, $b) {
            $r = $a % $b;
            return $r < 0 ? $r + $b : $r;
        };
        $runST = function ($f) {
            return $f();
        };
        $peekOr = function ($idx, &$arr) {
            return ($idx >= 0 && $idx < \count($arr)) ? $arr[$idx] : 0;
        };
        $poke = function ($idx, $val, &$arr) {
            if ($idx >= 0 && $idx < \count($arr)) {
                $arr[$idx] = $val;
            }
        };
        $h1 = function ($x) use ($mod) {
            $v = ((($x * 26543 + 17) << 32) >> 32) ^ (($x & 0xFFFFFFFF) >> 4);
            return $mod((($v << 32) >> 32), 16384);
        };
        $h2 = function ($x) use ($mod) {
            $v = ((($x * 15973 + 97) << 32) >> 32) ^ (($x & 0xFFFFFFFF) >> 6);
            return $mod((($v << 32) >> 32), 16384);
        };
        $h3 = function ($x) use ($mod) {
            $v = ((($x * 31337 + 53) << 32) >> 32) ^ (($x & 0xFFFFFFFF) >> 3);
            return $mod((($v << 32) >> 32), 16384);
        };
        $setBit = function ($pos, &$words) use ($peekOr, $poke) {
            $wIdx = ($pos & 0xFFFFFFFF) >> 4;
            $mask = 1 << ($pos & 15);
            $cur = $peekOr($wIdx, $words);
            $poke($wIdx, $cur | $mask, $words);
        };
        $getBit = function ($pos, &$words) use ($peekOr) {
            $wIdx = ($pos & 0xFFFFFFFF) >> 4;
            $mask = 1 << ($pos & 15);
            $cur = $peekOr($wIdx, $words);
            return ($cur & $mask) !== 0;
        };
        $queryStep = function ($limit, &$words, $st) use ($h1, $h2, $h3, $getBit) {
            if ($st->i >= $limit) {
                return (object)['done' => true, 'val' => $st->hits];
            }
            $b1 = $getBit($h1($st->i), $words);
            $b2 = $b1 ? $getBit($h2($st->i), $words) : false;
            $b3 = $b2 ? $getBit($h3($st->i), $words) : false;
            $hits = $b3 ? $st->hits + 1 : $st->hits;
            return (object)['done' => false, 'st' => (object)['i' => $st->i + 1, 'hits' => $hits]];
        };
        $runBloom = function ($n) use ($runST, $h1, $h2, $h3, $setBit, $queryStep) {
            return $runST(function () use ($n, $h1, $h2, $h3, $setBit, $queryStep) {
                $words = \array_fill(0, 1024, 0);
                for ($i = 0; $i < $n; $i++) {
                    $key = $i * 2;
                    $setBit($h1($key), $words);
                    $setBit($h2($key), $words);
                    $setBit($h3($key), $words);
                }
                $limit = $n * 2;
                $st = (object)['i' => 0, 'hits' => 0];
                for (;;) {
                    $step = $queryStep($limit, $words, $st);
                    if ($step->done) {
                        return $step->val;
                    }
                    $st = $step->st;
                }
            });
        };

        return function ($count) use ($runBloom) {
            return (($runBloom($count) << 32) >> 32);
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
