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
        $zeroPt = (object)['x' => 0.0, 'y' => 0.0];
        $atPt = function ($i, &$arr) use ($zeroPt) {
            return ($i >= 0 && $i < \count($arr)) ? $arr[$i] : $zeroPt;
        };
        $peekNum = function ($i, &$arr) {
            return ($i >= 0 && $i < \count($arr)) ? $arr[$i] : 0.0;
        };
        $pokeNum = function ($i, $v, &$arr) {
            if ($i >= 0 && $i < \count($arr)) {
                $arr[$i] = $v;
            }
        };
        $peekInt = function ($i, &$arr) {
            return ($i >= 0 && $i < \count($arr)) ? $arr[$i] : 0;
        };
        $pokeInt = function ($i, $v, &$arr) {
            if ($i >= 0 && $i < \count($arr)) {
                $arr[$i] = $v;
            }
        };

        $resetAcc = null;
        $resetAcc = function ($c, $k, &$sx, &$sy, &$cnt) use (&$resetAcc, $pokeNum, $pokeInt) {
            if ($c >= $k) {
                return;
            }
            $pokeNum($c, 0.0, $sx);
            $pokeNum($c, 0.0, $sy);
            $pokeInt($c, 0, $cnt);
            $resetAcc($c + 1, $k, $sx, $sy, $cnt);
        };

        $findNearest = null;
        $findNearest = function ($c, $k, $px, $py, $bestC, $bestD, &$cx, &$cy) use (&$findNearest, $peekNum) {
            if ($c >= $k) {
                return $bestC;
            }
            $mx = $peekNum($c, $cx);
            $my = $peekNum($c, $cy);
            $dx = $px - $mx;
            $dy = $py - $my;
            $d = $dx * $dx + $dy * $dy;
            if ($d < $bestD) {
                return $findNearest($c + 1, $k, $px, $py, $c, $d, $cx, $cy);
            }
            return $findNearest($c + 1, $k, $px, $py, $bestC, $bestD, $cx, $cy);
        };

        $assignAll = null;
        $assignAll = function ($i, $n, $k, &$pts, &$cx, &$cy, &$sx, &$sy, &$cnt) use (&$assignAll, $atPt, $findNearest, $peekNum, $peekInt, $pokeNum, $pokeInt) {
            if ($i >= $n) {
                return;
            }
            $p = $atPt($i, $pts);
            $best = $findNearest(0, $k, $p->x, $p->y, 0, 1.0e18, $cx, $cy);
            $oldX = $peekNum($best, $sx);
            $oldY = $peekNum($best, $sy);
            $oldC = $peekInt($best, $cnt);
            $pokeNum($best, $oldX + $p->x, $sx);
            $pokeNum($best, $oldY + $p->y, $sy);
            $pokeInt($best, $oldC + 1, $cnt);
            $assignAll($i + 1, $n, $k, $pts, $cx, $cy, $sx, $sy, $cnt);
        };

        $updateCentroids = null;
        $updateCentroids = function ($c, $k, &$cx, &$cy, &$sx, &$sy, &$cnt) use (&$updateCentroids, $peekInt, $peekNum, $pokeNum) {
            if ($c >= $k) {
                return;
            }
            $count = $peekInt($c, $cnt);
            if ($count > 0) {
                $ax = $peekNum($c, $sx);
                $ay = $peekNum($c, $sy);
                $inv = 1.0 / (float)$count;
                $pokeNum($c, $ax * $inv, $cx);
                $pokeNum($c, $ay * $inv, $cy);
            }
            $updateCentroids($c + 1, $k, $cx, $cy, $sx, $sy, $cnt);
        };

        $iterLoop = null;
        $iterLoop = function ($it, $maxIt, $n, $k, &$pts, &$cx, &$cy, &$sx, &$sy, &$cnt) use (&$iterLoop, $resetAcc, $assignAll, $updateCentroids) {
            if ($it >= $maxIt) {
                return;
            }
            $resetAcc(0, $k, $sx, $sy, $cnt);
            $assignAll(0, $n, $k, $pts, $cx, $cy, $sx, $sy, $cnt);
            $updateCentroids(0, $k, $cx, $cy, $sx, $sy, $cnt);
            $iterLoop($it + 1, $maxIt, $n, $k, $pts, $cx, $cy, $sx, $sy, $cnt);
        };

        $sumCentroids = null;
        $sumCentroids = function ($c, $k, $acc, &$cx, &$cy) use (&$sumCentroids, $peekNum) {
            if ($c >= $k) {
                return $acc;
            }
            $mx = $peekNum($c, $cx);
            $my = $peekNum($c, $cy);
            return $sumCentroids($c + 1, $k, ($acc + $mx * (float)($c + 1)) + $my * 2.0, $cx, $cy);
        };

        $kmeans = function ($k, $iters, $pts) use ($runST, $atPt, $iterLoop, $sumCentroids) {
            return $runST(function () use ($k, $iters, $pts, $atPt, $iterLoop, $sumCentroids) {
                $n = \count($pts);
                $cx = [];
                $cy = [];
                for ($i = 0; $i < $k; $i++) {
                    $p = $atPt($i * 19, $pts);
                    $cx[$i] = $p->x;
                    $cy[$i] = $p->y;
                }
                $sx = \array_fill(0, $k, 0.0);
                $sy = \array_fill(0, $k, 0.0);
                $cnt = \array_fill(0, $k, 0);
                $iterLoop(0, $iters, $n, $k, $pts, $cx, $cy, $sx, $sy, $cnt);
                return $sumCentroids(0, $k, 0.0, $cx, $cy);
            });
        };

        $pts0 = [];
        for ($i = 0; $i < $size; $i++) {
            $cluster = $mod($i, 8);
            $bx = (float)$mod($cluster, 4) * 10.0;
            $by = (float)\intdiv($cluster, 4) * 10.0;
            $jx = (float)($mod($i * 37 + 11, 29) - 14) * 0.25;
            $jy = (float)($mod($i * 53 + 7, 29) - 14) * 0.25;
            $pts0[] = (object)['x' => $bx + $jx, 'y' => $by + $jy];
        }

        return function ($count) use ($pts0, $kmeans, $mod) {
            $slice = $count === \count($pts0) ? $pts0 : \array_slice($pts0, 0, $count);
            $s = $kmeans(8, 15, $slice);
            return (($mod((int)\floor($s * 100.0) + 1000003, 1000003) << 32) >> 32);
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
