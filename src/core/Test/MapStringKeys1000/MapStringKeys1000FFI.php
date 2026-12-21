<?php
// FP-style native PHP implementation; preparation is outside the timed action.

$makeAction = function ($size) {
    return function () use ($size) {
        $pa = [];
        for ($i = 0; $i < 500; $i++) {
            $pa[] = ['key_' . (($i * 37) % 500), $i + 1];
        }
        $pb = [];
        for ($i = 0; $i < 500; $i++) {
            $pb[] = ['key_' . (250 + (($i * 41) % 500)), $i * 2 + 3];
        }
        $qs = [];
        for ($i = 0; $i < 1000; $i++) {
            $qs[] = 'key_' . (($i * 53) % 800);
        }
        return function ($count) use ($pa, $pb, $qs) {
            $ma = [];
            foreach ($pa as $pair) {
                $k = $pair[0];
                $ma[$k] = ($ma[$k] ?? 0) + $pair[1];
            }
            $mb = [];
            foreach ($pb as $pair) {
                $k = $pair[0];
                $mb[$k] = ($mb[$k] ?? 0) + $pair[1];
            }
            $merged = $ma;
            foreach ($mb as $k => $v) {
                $merged[$k] = ($merged[$k] ?? 0) + $v;
            }
            $filtered = \array_filter($merged, function ($v, $k) {
                return \strlen($k) >= 5 && ($v % 2) === 1;
            }, \ARRAY_FILTER_USE_BOTH);
            $hitSum = \array_reduce($qs, function ($acc, $k) use ($filtered) {
                return $acc + ($filtered[$k] ?? 0);
            }, 0);
            $foldSum = 0;
            foreach ($filtered as $k => $v) {
                $foldSum = ($foldSum + \strlen($k) + $v) % 1000003;
            }
            return ($hitSum + $foldSum) % 1000003;
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
