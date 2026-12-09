<?php
// Imperative native PHP implementation; preparation is outside the timed action.

$makeAction = function ($size) {
    return function () use ($size) {
        $total = $size * $size;
        $src = [];
        for ($i = 0; $i < $total; $i++) {
            $src[$i] = ($i * 53 + 17) % 256;
        }
        return function ($count) use ($src) {
            $ct = $count * $count;
            $blur = \array_fill(0, $ct, 0);
            $lim = $count - 1;
            for ($y = 1; $y < $lim; $y++) {
                $r0 = ($y - 1) * $count;
                $r1 = $y * $count;
                $r2 = ($y + 1) * $count;
                for ($x = 1; $x < $lim; $x++) {
                    $blur[$r1 + $x] = (
                        $src[$r0 + $x - 1] + ($src[$r0 + $x] << 1) + $src[$r0 + $x + 1] +
                        ($src[$r1 + $x - 1] << 1) + ($src[$r1 + $x] << 2) + ($src[$r1 + $x + 1] << 1) +
                        $src[$r2 + $x - 1] + ($src[$r2 + $x] << 1) + $src[$r2 + $x + 1]
                    ) >> 4;
                }
            }
            $acc = 0;
            for ($y = 1; $y < $lim; $y++) {
                $r0 = ($y - 1) * $count;
                $r1 = $y * $count;
                $r2 = ($y + 1) * $count;
                for ($x = 1; $x < $lim; $x++) {
                    $gx = ($blur[$r0 + $x + 1] + ($blur[$r1 + $x + 1] << 1) + $blur[$r2 + $x + 1]) -
                        ($blur[$r0 + $x - 1] + ($blur[$r1 + $x - 1] << 1) + $blur[$r2 + $x - 1]);
                    $gy = ($blur[$r2 + $x - 1] + ($blur[$r2 + $x] << 1) + $blur[$r2 + $x + 1]) -
                        ($blur[$r0 + $x - 1] + ($blur[$r0 + $x] << 1) + $blur[$r0 + $x + 1]);
                    if ($gx < 0) {
                        $gx = -$gx;
                    }
                    if ($gy < 0) {
                        $gy = -$gy;
                    }
                    $acc = ($acc * 3 + $gx + $gy) % 1000003;
                }
            }
            return (($acc << 32) >> 32);
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
