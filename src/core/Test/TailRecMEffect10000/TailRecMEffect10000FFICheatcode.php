<?php
// Imperative native PHP implementation; preparation is outside the timed action.

$makeAction = function ($size) {
    return function () use ($size) {
        return function ($count) {
            $v = 1;
            for ($i = 0; $i < $count; $i++) {
                $v = ($v * 3 + $i + 7) % 1000003;
            }
            return $v;
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
