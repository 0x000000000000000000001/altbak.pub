<?php
// Imperative native PHP implementation; preparation is outside the timed action.

$makeAction = function ($size) {
    return function () use ($size) {
        $pairs = [];
        for ($i = 0; $i < $size; $i++) {
            $pairs[] = ['k' . $i, $i + 1];
        }
        return function ($count) use ($pairs) {
            $obj = [];
            for ($i = 0; $i < $count; $i++) {
                $pair = $pairs[$i];
                $obj[$pair[0]] = $pair[1];
            }
            $total = 0;
            $sz = 0;
            foreach ($obj as $v) {
                $total += $v;
                $sz++;
            }
            return $total + $sz;
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
