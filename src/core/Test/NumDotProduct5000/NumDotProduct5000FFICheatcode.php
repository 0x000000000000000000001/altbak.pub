<?php
// Imperative native PHP implementation; preparation is outside the timed action.

$makeAction = function ($size) {
    return function () use ($size) {
        $xs = [];
        $ys = [];
        for ($i = 0; $i < $size; $i++) {
            $xs[$i] = (float)(($i * 17 + 3) % 97) * 0.125 + 0.5;
            $ys[$i] = (float)(($i * 31 + 7) % 89) * 0.125 + 0.25;
        }
        return function ($count) use ($xs, $ys) {
            $dot1 = 0.0;
            $sx1 = 0.0;
            $sy1 = 0.0;
            for ($i = 0; $i < $count; $i++) {
                $av = $xs[$i];
                $bv = $ys[$i];
                $dot1 += $av * $bv;
                $sx1 += $av * $av;
                $sy1 += $bv * $bv;
            }
            $r1 = $dot1 / (\sqrt($sx1) * \sqrt($sy1) + 1.0) + $dot1 * 0.001;

            $dot2 = 0.0;
            $sx2 = 0.0;
            $sy2 = 0.0;
            for ($i = 0; $i < $count; $i++) {
                $av = $ys[$i];
                $bv = $xs[$i];
                $dot2 += $av * $bv;
                $sx2 += $av * $av;
                $sy2 += $bv * $bv;
            }
            $r2 = $dot2 / (\sqrt($sx2) * \sqrt($sy2) + 1.0) + $dot2 * 0.001;

            $t1 = 0.0;
            for ($i = 0; $i < $count; $i++) {
                $t1 = ($t1 + $xs[$i] * 1.07) + 0.25;
            }
            $t2 = 0.0;
            for ($i = 0; $i < $count; $i++) {
                $t2 = ($t2 + $ys[$i] * 1.13) + 0.25;
            }
            $r3 = $t1 + $t2;
            $v = (int)\floor(($r1 + $r2 + $r3 * 0.01) * 100.0);
            $r = $v % 1000003;
            if ($r < 0) {
                $r += 1000003;
            }
            return (($r << 32) >> 32);
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
