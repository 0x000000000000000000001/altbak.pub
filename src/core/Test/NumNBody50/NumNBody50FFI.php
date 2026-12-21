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
        $defaultBody = (object)[
            'x' => 0.0,
            'y' => 0.0,
            'z' => 0.0,
            'vx' => 0.0,
            'vy' => 0.0,
            'vz' => 0.0,
            'mass' => 1.0,
        ];
        $peekBody = function ($i, &$arr) use ($defaultBody) {
            return ($i >= 0 && $i < \count($arr)) ? $arr[$i] : $defaultBody;
        };
        $pokeBody = function ($i, $b, &$arr) {
            if ($i >= 0 && $i < \count($arr)) {
                $arr[$i] = $b;
            }
        };

        $pairInner = null;
        $pairInner = function ($dt, $j, $n, $bi, &$bodies) use (&$pairInner, $peekBody, $pokeBody) {
            if ($j >= $n) {
                return $bi;
            }
            $bj = $peekBody($j, $bodies);
            $dx = $bi->x - $bj->x;
            $dy = $bi->y - $bj->y;
            $dz = $bi->z - $bj->z;
            $d2 = $dx * $dx + $dy * $dy + $dz * $dz + 0.01;
            $invDist = 1.0 / \sqrt($d2);
            $mag = $dt * $invDist * $invDist * $invDist;
            $bi2 = (object)[
                'x' => $bi->x,
                'y' => $bi->y,
                'z' => $bi->z,
                'vx' => $bi->vx - $dx * $bj->mass * $mag,
                'vy' => $bi->vy - $dy * $bj->mass * $mag,
                'vz' => $bi->vz - $dz * $bj->mass * $mag,
                'mass' => $bi->mass,
            ];
            $bj2 = (object)[
                'x' => $bj->x,
                'y' => $bj->y,
                'z' => $bj->z,
                'vx' => $bj->vx + $dx * $bi->mass * $mag,
                'vy' => $bj->vy + $dy * $bi->mass * $mag,
                'vz' => $bj->vz + $dz * $bi->mass * $mag,
                'mass' => $bj->mass,
            ];
            $pokeBody($j, $bj2, $bodies);
            return $pairInner($dt, $j + 1, $n, $bi2, $bodies);
        };

        $pairOuter = null;
        $pairOuter = function ($dt, $i, $n, &$bodies) use (&$pairOuter, $peekBody, $pokeBody, $pairInner) {
            if ($i >= $n) {
                return;
            }
            $bi = $peekBody($i, $bodies);
            $bi2 = $pairInner($dt, $i + 1, $n, $bi, $bodies);
            $pokeBody($i, $bi2, $bodies);
            $pairOuter($dt, $i + 1, $n, $bodies);
        };

        $advance = null;
        $advance = function ($dt, $i, $n, &$bodies) use (&$advance, $peekBody, $pokeBody) {
            if ($i >= $n) {
                return;
            }
            $b = $peekBody($i, $bodies);
            $b2 = (object)[
                'x' => $b->x + $dt * $b->vx,
                'y' => $b->y + $dt * $b->vy,
                'z' => $b->z + $dt * $b->vz,
                'vx' => $b->vx,
                'vy' => $b->vy,
                'vz' => $b->vz,
                'mass' => $b->mass,
            ];
            $pokeBody($i, $b2, $bodies);
            $advance($dt, $i + 1, $n, $bodies);
        };

        $stepLoop = null;
        $stepLoop = function ($dt, $s, $maxS, $n, &$bodies) use (&$stepLoop, $pairOuter, $advance) {
            if ($s >= $maxS) {
                return;
            }
            $pairOuter($dt, 0, $n, $bodies);
            $advance($dt, 0, $n, $bodies);
            $stepLoop($dt, $s + 1, $maxS, $n, $bodies);
        };

        $energy = null;
        $energy = function ($i, $n, $acc, &$bodies) use (&$energy, $peekBody) {
            if ($i >= $n) {
                return $acc;
            }
            $b = $peekBody($i, $bodies);
            $ke = 0.5 * $b->mass * ($b->vx * $b->vx + $b->vy * $b->vy + $b->vz * $b->vz);
            $pos = \abs($b->x) + \abs($b->y) + \abs($b->z);
            return $energy($i + 1, $n, ($acc + $ke) + $pos * 0.01, $bodies);
        };

        $stepNBody = function ($dt, $steps, $initial) use ($runST, $stepLoop, $energy) {
            return $runST(function () use ($dt, $steps, $initial, $stepLoop, $energy) {
                $n = \count($initial);
                $bodies = $initial;
                $stepLoop($dt, 0, $steps, $n, $bodies);
                return $energy(0, $n, 0.0, $bodies);
            });
        };

        $bodies0 = [];
        for ($i = 0; $i < 24; $i++) {
            $fi = (float)($i + 1);
            $bodies0[] = (object)[
                'x' => \sin($fi * 0.7) * 2.5,
                'y' => \cos($fi * 1.1) * 2.5,
                'z' => \sin($fi * 1.7) * 1.2,
                'vx' => \cos($fi * 0.5) * 0.2,
                'vy' => \sin($fi * 0.9) * 0.2,
                'vz' => \cos($fi * 1.3) * 0.1,
                'mass' => 0.5 + (float)$mod($i, 5) * 0.25,
            ];
        }

        return function ($steps) use ($bodies0, $stepNBody, $mod) {
            $e = $stepNBody(0.01, $steps, $bodies0);
            return (($mod((int)\floor($e * 1000.0), 1000003) << 32) >> 32);
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
