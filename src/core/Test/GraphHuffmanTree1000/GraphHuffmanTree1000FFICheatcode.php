<?php
// Imperative native PHP implementation; preparation is outside the timed action.

$makeAction = function ($size) {
    return function () use ($size) {
        $n0 = $size > 0 ? (int)$size : 0;
        $syms = [];
        for ($i = 0; $i < $n0; $i++) {
            $syms[$i] = ($i * 37 + 11) % 256;
        }

        return function ($count) use ($syms, $n0) {
            $k = $count < 0 ? 0 : ($count > $n0 ? $n0 : (int)$count);
            $freqs = \array_fill(0, 256, 0);
            for ($i = 0; $i < $k; $i++) {
                $freqs[$syms[$i]]++;
            }

            $nw = [];
            $nsym = [];
            $nl = [];
            $nr = [];
            $heap = [];
            $np = 0;
            $hsz = 0;

            for ($i = 0; $i < 256; $i++) {
                $w = $freqs[$i];
                if ($w > 0) {
                    $nw[$np] = $w;
                    $nsym[$np] = $i;
                    $nl[$np] = -1;
                    $nr[$np] = -1;
                    $idx = $hsz++;
                    $heap[$idx] = $np++;
                    while ($idx > 0) {
                        $p = ($idx - 1) >> 1;
                        if ($nw[$heap[$idx]] < $nw[$heap[$p]]) {
                            $t = $heap[$idx];
                            $heap[$idx] = $heap[$p];
                            $heap[$p] = $t;
                            $idx = $p;
                        } else {
                            break;
                        }
                    }
                }
            }

            if ($hsz === 0) {
                $bits = 0;
            } else {
                while ($hsz > 1) {
                    $a = $heap[0];
                    $hsz--;
                    $heap[0] = $heap[$hsz];
                    $idx = 0;
                    for (;;) {
                        $l = ($idx << 1) + 1;
                        if ($l >= $hsz) {
                            break;
                        }
                        $s = $l;
                        $rIdx = $l + 1;
                        if ($rIdx < $hsz && $nw[$heap[$rIdx]] < $nw[$heap[$l]]) {
                            $s = $rIdx;
                        }
                        if ($nw[$heap[$s]] < $nw[$heap[$idx]]) {
                            $t = $heap[$idx];
                            $heap[$idx] = $heap[$s];
                            $heap[$s] = $t;
                            $idx = $s;
                        } else {
                            break;
                        }
                    }

                    $b = $heap[0];
                    $hsz--;
                    $heap[0] = $heap[$hsz];
                    if ($hsz > 0) {
                        $idx = 0;
                        for (;;) {
                            $l = ($idx << 1) + 1;
                            if ($l >= $hsz) {
                                break;
                            }
                            $s = $l;
                            $rIdx = $l + 1;
                            if ($rIdx < $hsz && $nw[$heap[$rIdx]] < $nw[$heap[$l]]) {
                                $s = $rIdx;
                            }
                            if ($nw[$heap[$s]] < $nw[$heap[$idx]]) {
                                $t = $heap[$idx];
                                $heap[$idx] = $heap[$s];
                                $heap[$s] = $t;
                                $idx = $s;
                            } else {
                                break;
                            }
                        }
                    }

                    $nw[$np] = $nw[$a] + $nw[$b];
                    $nsym[$np] = -1;
                    $nl[$np] = $a;
                    $nr[$np] = $b;
                    $idx = $hsz++;
                    $heap[$idx] = $np++;
                    while ($idx > 0) {
                        $p = ($idx - 1) >> 1;
                        if ($nw[$heap[$idx]] < $nw[$heap[$p]]) {
                            $t = $heap[$idx];
                            $heap[$idx] = $heap[$p];
                            $heap[$p] = $t;
                            $idx = $p;
                        } else {
                            break;
                        }
                    }
                }

                $bits = 0;
                $stkN = [$heap[0]];
                $stkD = [0];
                $sp = 1;
                while ($sp > 0) {
                    $sp--;
                    $node = $stkN[$sp];
                    $depth = $stkD[$sp];
                    $left = $nl[$node];
                    if ($left < 0) {
                        $bits = ($bits + $nw[$node] * $depth + $nsym[$node]) % 1000003;
                    } else {
                        $stkN[$sp] = $nr[$node];
                        $stkD[$sp] = $depth + 1;
                        $sp++;
                        $stkN[$sp] = $left;
                        $stkD[$sp] = $depth + 1;
                        $sp++;
                    }
                }
            }

            $acc = $bits;
            for ($i = 0; $i < 256; $i++) {
                $acc = ($acc * 3 + $freqs[$i]) % 1000003;
            }
            return (($acc << 32) >> 32);
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
