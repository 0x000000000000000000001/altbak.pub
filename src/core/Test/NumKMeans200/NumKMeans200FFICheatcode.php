<?php
// Imperative native PHP implementation; preparation is outside the timed action.

$makeAction = function ($size) {
    return function () use ($size) {
        $px = [];
        $py = [];
        for ($i = 0; $i < $size; $i++) {
            $cl = $i % 8;
            $px[$i] = (float)($cl % 4) * 10.0 + (float)(($i * 37 + 11) % 29 - 14) * 0.25;
            $py[$i] = (float)($cl >> 2) * 10.0 + (float)(($i * 53 + 7) % 29 - 14) * 0.25;
        }
        return function ($count) use ($px, $py) {
            $cx = [];
            $cy = [];
            for ($c = 0; $c < 8; $c++) {
                $idx = $c * 19;
                $cx[$c] = $idx < $count ? $px[$idx] : 0.0;
                $cy[$c] = $idx < $count ? $py[$idx] : 0.0;
            }
            for ($it = 0; $it < 15; $it++) {
                $sx = [0.0, 0.0, 0.0, 0.0, 0.0, 0.0, 0.0, 0.0];
                $sy = [0.0, 0.0, 0.0, 0.0, 0.0, 0.0, 0.0, 0.0];
                $cnt = [0, 0, 0, 0, 0, 0, 0, 0];
                for ($i = 0; $i < $count; $i++) {
                    $x = $px[$i];
                    $y = $py[$i];
                    $best = 0;
                    $bestD = 1.0e18;
                    for ($c = 0; $c < 8; $c++) {
                        $dx = $x - $cx[$c];
                        $dy = $y - $cy[$c];
                        $d = $dx * $dx + $dy * $dy;
                        if ($d < $bestD) {
                            $bestD = $d;
                            $best = $c;
                        }
                    }
                    $sx[$best] += $x;
                    $sy[$best] += $y;
                    $cnt[$best]++;
                }
                for ($c = 0; $c < 8; $c++) {
                    if ($cnt[$c] > 0) {
                        $inv = 1.0 / (float)$cnt[$c];
                        $cx[$c] = $sx[$c] * $inv;
                        $cy[$c] = $sy[$c] * $inv;
                    }
                }
            }
            $s = 0.0;
            for ($c = 0; $c < 8; $c++) {
                $s = ($s + $cx[$c] * (float)($c + 1)) + $cy[$c] * 2.0;
            }
            $r = ((int)\floor($s * 100.0) + 1000003) % 1000003;
            if ($r < 0) {
                $r += 1000003;
            }
            return (($r << 32) >> 32);
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
