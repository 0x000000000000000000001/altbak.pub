<?php
// Imperative native PHP implementation; preparation is outside the timed action.

$makeAction = function ($size) {
    return function () use ($size) {
        $n0 = $size > 0 ? (int)$size : 0;
        $ex = [];
        $ey1 = [];
        $ey2 = [];
        $ed = [];
        $k = 0;
        for ($i = 0; $i < $n0; $i++) {
            $x1 = ($i * 37 + 11) % 420;
            $y1 = ($i * 53 + 7) % 420;
            $w = 10 + (($i * 19 + 3) % 70);
            $h = 10 + (($i * 23 + 5) % 70);
            $y2 = $y1 + $h;

            $ex[$k] = $x1;
            $ey1[$k] = $y1;
            $ey2[$k] = $y2;
            $ed[$k] = 1;
            $k++;

            $ex[$k] = $x1 + $w;
            $ey1[$k] = $y1;
            $ey2[$k] = $y2;
            $ed[$k] = -1;
            $k++;
        }
        $totalEvents = $k;

        return function ($count) use ($ex, $ey1, $ey2, $ed, $totalEvents) {
            $m = $count <= 0 ? 0 : (int)$count * 2;
            if ($m > $totalEvents) {
                $m = $totalEvents;
            }
            $order = [];
            for ($i = 0; $i < $m; $i++) {
                $order[$i] = ($ex[$i] << 32) | $i;
            }
            \sort($order, \SORT_NUMERIC);

            $cover = \array_fill(0, 500, 0);
            $prevX = 0;
            $active = 0;
            $area = 0;
            for ($i = 0; $i < $m; $i++) {
                $idx = $order[$i] & 0xFFFFFFFF;
                $x = $ex[$idx];
                $area = ($area + ($x - $prevX) * $active) % 1000003;
                $d = $ed[$idx];
                $yEnd = $ey2[$idx];
                for ($y = $ey1[$idx]; $y < $yEnd; $y++) {
                    $c = $cover[$y];
                    $c2 = $c + $d;
                    $cover[$y] = $c2;
                    if ($c === 0 && $c2 > 0) {
                        $active++;
                    } elseif ($c > 0 && $c2 === 0) {
                        $active--;
                    }
                }
                $prevX = $x;
            }
            return (($area << 32) >> 32);
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
