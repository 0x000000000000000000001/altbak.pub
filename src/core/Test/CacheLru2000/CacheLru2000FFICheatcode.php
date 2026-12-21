<?php
// Imperative native PHP implementation; preparation is outside the timed action.

$makeAction = function ($size) {
    return function () use ($size) {
        $opIsPut = [];
        $opK = [];
        $opV = [];
        for ($i = 0; $i < $size; $i++) {
            $opIsPut[$i] = ($i % 3 === 0);
            $opK[$i] = ($i * 37 + 13) % 192;
            $opV[$i] = ($i * 11 + 5) % 997;
        }
        return function ($count) use ($opIsPut, $opK, $opV) {
            $cache = [];
            $sz = 0;
            $acc = 0;
            for ($i = 0; $i < $count; $i++) {
                $k = $opK[$i];
                if (!$opIsPut[$i]) {
                    if (!isset($cache[$k])) {
                        $acc = ($acc * 3 + 1) % 1000003;
                    } else {
                        $v = $cache[$k];
                        unset($cache[$k]);
                        $cache[$k] = $v;
                        $acc = ($acc * 3 + $v) % 1000003;
                    }
                } else {
                    if (isset($cache[$k])) {
                        unset($cache[$k]);
                    } elseif ($sz >= 128) {
                        unset($cache[\array_key_first($cache)]);
                    } else {
                        $sz++;
                    }
                    $cache[$k] = $opV[$i];
                }
            }
            return (($acc << 32) >> 32);
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
