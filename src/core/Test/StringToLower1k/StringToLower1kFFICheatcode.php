<?php
// Imperative native PHP implementation; preparation is outside the timed action.

$makeAction = function ($size) {
    return function () use ($size) {
        $input = \str_repeat('HelloWorld_PureScript2026 ', $size);
        return function ($_count) use ($input) {
            $out = \strtolower($input);
            $total = 0;
            $len = \strlen($out);
            for ($i = 0; $i < $len; $i++) {
                $total += \ord($out[$i]);
            }
            return $total;
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
