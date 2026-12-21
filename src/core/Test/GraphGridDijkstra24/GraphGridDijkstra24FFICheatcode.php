<?php
// Imperative native PHP implementation; preparation is outside the timed action.

$makeAction = function ($size) {
    return function () use ($size) {
        $fixtureSize = $size > 0 ? (int)$size : 0;
        $total0 = $fixtureSize * $fixtureSize;
        $weights = [];
        for ($i = 0; $i < $total0; $i++) {
            $weights[$i] = 1 + (($i * 29 + 13) % 19);
        }

        return function ($count) use ($weights, $fixtureSize) {
            $sz = $count < 0 ? 0 : ($count > $fixtureSize ? $fixtureSize : (int)$count);
            if ($sz === 0) {
                return 0;
            }
            $total = $sz * $sz;
            $dist = \array_fill(0, $total, 1000000000);
            $hd = [];
            $hn = [];
            $w0 = $weights[0];
            $dist[0] = $w0;
            $hd[0] = $w0;
            $hn[0] = 0;
            $hsz = 1;
            $nbs = [0, 0, 0, 0];

            while ($hsz > 0) {
                $d = $hd[0];
                $u = $hn[0];
                $hsz--;
                if ($hsz > 0) {
                    $hd[0] = $hd[$hsz];
                    $hn[0] = $hn[$hsz];
                    $idx = 0;
                    for (;;) {
                        $l = ($idx << 1) + 1;
                        if ($l >= $hsz) {
                            break;
                        }
                        $s = $l;
                        $rIdx = $l + 1;
                        if ($rIdx < $hsz && $hd[$rIdx] < $hd[$l]) {
                            $s = $rIdx;
                        }
                        if ($hd[$s] < $hd[$idx]) {
                            $td = $hd[$idx];
                            $hd[$idx] = $hd[$s];
                            $hd[$s] = $td;
                            $tn = $hn[$idx];
                            $hn[$idx] = $hn[$s];
                            $hn[$s] = $tn;
                            $idx = $s;
                        } else {
                            break;
                        }
                    }
                }
                if ($d > $dist[$u]) {
                    continue;
                }
                $r = \intdiv($u, $sz);
                $c = $u % $sz;
                $nn = 0;
                if ($r > 0) {
                    $nbs[$nn++] = $u - $sz;
                }
                if ($r + 1 < $sz) {
                    $nbs[$nn++] = $u + $sz;
                }
                if ($c > 0) {
                    $nbs[$nn++] = $u - 1;
                }
                if ($c + 1 < $sz) {
                    $nbs[$nn++] = $u + 1;
                }
                for ($k = 0; $k < $nn; $k++) {
                    $v = $nbs[$k];
                    $nd = $d + $weights[$v];
                    if ($nd < $dist[$v]) {
                        $dist[$v] = $nd;
                        $idx = $hsz++;
                        $hd[$idx] = $nd;
                        $hn[$idx] = $v;
                        while ($idx > 0) {
                            $p = ($idx - 1) >> 1;
                            if ($hd[$idx] < $hd[$p]) {
                                $td = $hd[$idx];
                                $hd[$idx] = $hd[$p];
                                $hd[$p] = $td;
                                $tn = $hn[$idx];
                                $hn[$idx] = $hn[$p];
                                $hn[$p] = $tn;
                                $idx = $p;
                            } else {
                                break;
                            }
                        }
                    }
                }
            }

            $acc = 0;
            for ($i = 0; $i < $total; $i++) {
                $acc = ($acc * 7 + $dist[$i]) % 1000003;
            }
            return (($acc << 32) >> 32);
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
