<?php
// Imperative native PHP implementation; preparation is outside the timed action.

$makeAction = function ($size) {
    return function () use ($size) {
        $obj = [];
        for ($i = 0; $i < $size; $i++) {
            $obj['k' . $i] = $i + 1;
        }
        return function ($_count) use ($obj) {
            $out = [];
            foreach ($obj as $k => $val) {
                $v = $val * 3 + 1;
                if (($v & 1) === 0) {
                    $out[$k] = $v;
                }
            }
            $total = 0;
            $sz = 0;
            foreach ($out as $v) {
                $total += $v;
                $sz++;
            }
            return $total + $sz;
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
