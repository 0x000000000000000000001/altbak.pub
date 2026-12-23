<?php
// Imperative native PHP implementation; preparation is outside the timed action.

$makeAction = function ($size) {
    return function () use ($size) {
        $initX = [];
        $initY = [];
        $initZ = [];
        $initVx = [];
        $initVy = [];
        $initVz = [];
        $mass = [];
        for ($i = 0; $i < 24; $i++) {
            $fi = (float)($i + 1);
            $initX[$i] = \sin($fi * 0.7) * 2.5;
            $initY[$i] = \cos($fi * 1.1) * 2.5;
            $initZ[$i] = \sin($fi * 1.7) * 1.2;
            $initVx[$i] = \cos($fi * 0.5) * 0.2;
            $initVy[$i] = \sin($fi * 0.9) * 0.2;
            $initVz[$i] = \cos($fi * 1.3) * 0.1;
            $mass[$i] = 0.5 + (float)($i % 5) * 0.25;
        }
        return function ($steps) use ($initX, $initY, $initZ, $initVx, $initVy, $initVz, $mass) {
            $bx = $initX;
            $by = $initY;
            $bz = $initZ;
            $vx = $initVx;
            $vy = $initVy;
            $vz = $initVz;
            $dt = 0.01;
            for ($s = 0; $s < $steps; $s++) {
                for ($i = 0; $i < 24; $i++) {
                    $bix = $bx[$i];
                    $biy = $by[$i];
                    $biz = $bz[$i];
                    $bvx = $vx[$i];
                    $bvy = $vy[$i];
                    $bvz = $vz[$i];
                    $bm = $mass[$i];
                    for ($j = $i + 1; $j < 24; $j++) {
                        $dx = $bix - $bx[$j];
                        $dy = $biy - $by[$j];
                        $dz = $biz - $bz[$j];
                        $d2 = $dx * $dx + $dy * $dy + $dz * $dz + 0.01;
                        $inv = 1.0 / \sqrt($d2);
                        $mag = $dt * $inv * $inv * $inv;
                        $mj = $mass[$j];
                        $bvx -= $dx * $mj * $mag;
                        $bvy -= $dy * $mj * $mag;
                        $bvz -= $dz * $mj * $mag;
                        $vx[$j] += $dx * $bm * $mag;
                        $vy[$j] += $dy * $bm * $mag;
                        $vz[$j] += $dz * $bm * $mag;
                    }
                    $vx[$i] = $bvx;
                    $vy[$i] = $bvy;
                    $vz[$i] = $bvz;
                }
                for ($i = 0; $i < 24; $i++) {
                    $bx[$i] += $dt * $vx[$i];
                    $by[$i] += $dt * $vy[$i];
                    $bz[$i] += $dt * $vz[$i];
                }
            }
            $e = 0.0;
            for ($i = 0; $i < 24; $i++) {
                $ke = 0.5 * $mass[$i] * ($vx[$i] * $vx[$i] + $vy[$i] * $vy[$i] + $vz[$i] * $vz[$i]);
                $pos = \abs($bx[$i]) + \abs($by[$i]) + \abs($bz[$i]);
                $e = ($e + $ke) + $pos * 0.01;
            }
            $r = ((int)\floor($e * 1000.0)) % 1000003;
            if ($r < 0) {
                $r += 1000003;
            }
            return (($r << 32) >> 32);
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
