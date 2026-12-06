<?php
// FP-style native PHP implementation; preparation is outside the timed action.

$makeAction = function ($size) {
    return function () use ($size) {
        $makeStage = function ($cfg) {
            return function ($x) use ($cfg) {
                return (($x * $cfg->a + $cfg->b) ^ $cfg->c) & 1048575;
            };
        };
        $stages = [];
        for ($i = 0; $i < $size; $i++) {
            $stages[] = (object)[
                'a' => (($i * 7 + 3) % 19) + 1,
                'b' => ($i * 13 + 5) % 97,
                'c' => ($i * 29 + 11) % 251,
            ];
        }
        return function ($count) use ($stages, $makeStage) {
            $slice = $count === \count($stages) ? $stages : \array_slice($stages, 0, $count);
            $pipeline = \array_reduce($slice, function ($acc, $cfg) use ($makeStage) {
                $f = $makeStage($cfg);
                return function ($x) use ($f, $acc) {
                    return $f($acc($x));
                };
            }, function ($x) {
                return $x;
            });
            $acc = 7;
            for ($k = 10; $k > 0; $k--) {
                $acc = ($acc + $pipeline($acc + $k)) % 1000003;
            }
            return $acc;
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
