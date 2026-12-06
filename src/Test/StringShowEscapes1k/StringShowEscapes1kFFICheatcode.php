<?php
// Imperative native PHP implementation; preparation is outside the timed action.

$makeAction = function ($size) {
    return function () use ($size) {
        $input = \str_repeat("line\"a\\b\tc\n123456789", $size);
        return function ($_count) use ($input) {
            $out = \json_encode($input, \JSON_UNESCAPED_SLASHES);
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
