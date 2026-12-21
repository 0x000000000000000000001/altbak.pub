<?php
// Imperative native PHP implementation; preparation is outside the timed action.

$makeAction = function ($size) {
    return function () use ($size) {
        $ka = [];
        $ks = [];
        for ($i = 0; $i < $size; $i++) {
            $a = ($i * 19) % 97;
            $ka[$i] = $a;
            $ks[$i] = $a . "\0tag_" . ($i % 29);
        }
        return function ($count) use ($ks) {
            $m = [];
            for ($i = 0; $i < $count; $i++) {
                $k = $ks[$i];
                $m[$k] = ($m[$k] ?? 0) + 1;
            }
            $delN = $count < 200 ? $count : 200;
            for ($i = 0; $i < $delN; $i++) {
                $k = $ks[$i];
                if (isset($m[$k]) && ($m[$k] % 3) === 0) {
                    unset($m[$k]);
                }
            }
            $hitSum = 0;
            for ($i = 0; $i < $count; $i++) {
                $hitSum += $m[$ks[$i]] ?? 0;
            }
            $foldSum = 0;
            foreach ($m as $k => $v) {
                $a = (int)$k;
                $foldSum = ($foldSum + $a * 7 + $v) % 1000003;
            }
            return ($hitSum + $foldSum) % 1000003;
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
