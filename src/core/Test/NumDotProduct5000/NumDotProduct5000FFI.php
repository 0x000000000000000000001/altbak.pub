<?php
// FP-style native PHP implementation; preparation is outside the timed action.

$makeAction = function ($size) {
    return function () use ($size) {
        $mod = function ($a, $b) {
            $r = $a % $b;
            return $r < 0 ? $r + $b : $r;
        };
        $at = function (&$xs, $i) {
            return ($i >= 0 && $i < \count($xs)) ? $xs[$i] : 0.0;
        };
        $dotStep = function ($acc, $a, $b) {
            return (object)[
                'dot' => $acc->dot + $a * $b,
                'sx' => $acc->sx + $a * $a,
                'sy' => $acc->sy + $b * $b,
            ];
        };
        $dotAndNorm = function ($xs, $ys) use ($at, $dotStep) {
            $n = \count($xs);
            $acc = (object)['dot' => 0.0, 'sx' => 0.0, 'sy' => 0.0];
            for ($i = 0; $i < $n; $i++) {
                $acc = $dotStep($acc, $at($xs, $i), $at($ys, $i));
            }
            return $acc->dot / (\sqrt($acc->sx) * \sqrt($acc->sy) + 1.0) + $acc->dot * 0.001;
        };
        $taxStep = function ($rate, $acc, $a) {
            return ($acc + $a * $rate) + 0.25;
        };
        $taxedSum = function ($rate, $xs) use ($at, $taxStep) {
            $n = \count($xs);
            $acc = 0.0;
            for ($i = 0; $i < $n; $i++) {
                $acc = $taxStep($rate, $acc, $at($xs, $i));
            }
            return $acc;
        };

        $xs = [];
        $ys = [];
        for ($i = 0; $i < $size; $i++) {
            $xs[] = (float)$mod($i * 17 + 3, 97) * 0.125 + 0.5;
            $ys[] = (float)$mod($i * 31 + 7, 89) * 0.125 + 0.25;
        }

        return function ($count) use ($xs, $ys, $dotAndNorm, $taxedSum, $mod) {
            $a = $count === \count($xs) ? $xs : \array_slice($xs, 0, $count);
            $b = $count === \count($ys) ? $ys : \array_slice($ys, 0, $count);
            $r1 = $dotAndNorm($a, $b);
            $r2 = $dotAndNorm($b, $a);
            $r3 = $taxedSum(1.07, $a) + $taxedSum(1.13, $b);
            $v = (int)\floor(($r1 + $r2 + $r3 * 0.01) * 100.0);
            return (($mod($v, 1000003) << 32) >> 32);
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
