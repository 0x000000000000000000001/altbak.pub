<?php
// Imperative native PHP implementation; preparation is outside the timed action.

$makeAction = function ($size) {
    return function () use ($size) {
        $paK = [];
        $paV = [];
        $pbK = [];
        $pbV = [];
        $qs = [];
        for ($i = 0; $i < 500; $i++) {
            $paK[$i] = 'key_' . (($i * 37) % 500);
            $paV[$i] = $i + 1;
            $pbK[$i] = 'key_' . (250 + (($i * 41) % 500));
            $pbV[$i] = $i * 2 + 3;
        }
        for ($i = 0; $i < 1000; $i++) {
            $qs[$i] = 'key_' . (($i * 53) % 800);
        }
        return function ($count) use ($paK, $paV, $pbK, $pbV, $qs) {
            $m = [];
            for ($i = 0; $i < 500; $i++) {
                $k = $paK[$i];
                $m[$k] = ($m[$k] ?? 0) + $paV[$i];
            }
            for ($i = 0; $i < 500; $i++) {
                $k = $pbK[$i];
                $m[$k] = ($m[$k] ?? 0) + $pbV[$i];
            }
            $foldSum = 0;
            foreach ($m as $k => $v) {
                if (\strlen($k) >= 5 && ($v & 1) === 1) {
                    $foldSum = ($foldSum + \strlen($k) + $v) % 1000003;
                } else {
                    unset($m[$k]);
                }
            }
            $hitSum = 0;
            for ($i = 0; $i < 1000; $i++) {
                $hitSum += $m[$qs[$i]] ?? 0;
            }
            return ($hitSum + $foldSum) % 1000003;
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
