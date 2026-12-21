<?php
// FP-style native PHP implementation; preparation is outside the timed action.

$makeAction = function ($size) {
    return function () use ($size) {
        $obj = [];
        $queries = [];
        for ($i = 0; $i < $size; $i++) {
            $obj['k' . $i] = $i + 1;
            $queries[] = ($i % 2 === 0 ? 'k' : 'm') . $i;
        }
        return function ($count) use ($obj, $queries) {
            $qs = $count === \count($queries) ? $queries : \array_slice($queries, 0, $count);
            return \array_reduce($qs, function ($acc, $k) use ($obj) {
                return $acc + (\array_key_exists($k, $obj) ? $obj[$k] : 0);
            }, 0);
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
