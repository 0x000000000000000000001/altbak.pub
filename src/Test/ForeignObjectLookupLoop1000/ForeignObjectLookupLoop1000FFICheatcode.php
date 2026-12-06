<?php
// Imperative native PHP implementation; preparation is outside the timed action.

$makeAction = function ($size) {
    return function () use ($size) {
        $obj = [];
        $queries = [];
        for ($i = 0; $i < $size; $i++) {
            $obj['k' . $i] = $i + 1;
            $queries[] = ($i % 2 === 0 ? 'k' : 'm') . $i;
        }
        return function ($count) use ($obj, $queries) {
            $acc = 0;
            for ($i = 0; $i < $count; $i++) {
                $acc += $obj[$queries[$i]] ?? 0;
            }
            return $acc;
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
