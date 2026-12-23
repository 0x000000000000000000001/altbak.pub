<?php
// Imperative native PHP implementation; preparation is outside the timed action.

$makeAction = function ($size) {
    return function () use ($size) {
        $initGrid = [];
        for ($i = 0; $i < 1024; $i++) {
            $initGrid[$i] = (($i * 17 + 3) % 5) < 2 ? 1 : 0;
        }

        return function ($gens) use ($initGrid) {
            $maxG = $gens > 0 ? (int)$gens : 0;
            $cur = $initGrid;
            $nxt = \array_fill(0, 1024, 0);
            for ($g = 0; $g < $maxG; $g++) {
                for ($y = 0; $y < 32; $y++) {
                    $ym = (($y - 1) & 31) << 5;
                    $y0 = $y << 5;
                    $yp = (($y + 1) & 31) << 5;
                    for ($x = 0; $x < 32; $x++) {
                        $xm = ($x - 1) & 31;
                        $xp = ($x + 1) & 31;
                        $nb = $cur[$ym + $xm] + $cur[$ym + $x] + $cur[$ym + $xp]
                            + $cur[$y0 + $xm] + $cur[$y0 + $xp]
                            + $cur[$yp + $xm] + $cur[$yp + $x] + $cur[$yp + $xp];
                        $idx = $y0 + $x;
                        $nxt[$idx] = ($nb === 3 || ($cur[$idx] === 1 && $nb === 2)) ? 1 : 0;
                    }
                }
                $tmp = $cur;
                $cur = $nxt;
                $nxt = $tmp;
            }
            $acc = 0;
            for ($i = 0; $i < 1024; $i++) {
                $acc = ($acc + $cur[$i] * ($i + 1)) % 1000003;
            }
            return (($acc << 32) >> 32);
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
