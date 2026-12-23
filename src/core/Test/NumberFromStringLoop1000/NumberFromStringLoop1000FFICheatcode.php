<?php
// Imperative native PHP implementation; preparation is outside the timed action.

$makeAction = function ($size) {
    return function () use ($size) {
        $samples = [];
        for ($i = 0; $i < $size; $i++) {
            $r = $i & 3;
            if ($r === 0) {
                $samples[] = ($i % 97) . '.25';
            } elseif ($r === 1) {
                $samples[] = '-' . (($i % 53) + 1) . '.5';
            } elseif ($r === 2) {
                $samples[] = (($i % 9) + 1) . '.5e2';
            } else {
                $samples[] = 'badnum' . $i;
            }
        }
        return function ($count) use ($samples) {
            $total = 0.0;
            for ($i = 0; $i < $count; $i++) {
                $s = $samples[$i];
                if (\is_numeric($s)) {
                    $v = (float)$s;
                    $total += \is_finite($v) ? $v : -1.0;
                } else {
                    $total -= 1.0;
                }
            }
            return (int)\floor($total * 100.0);
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
