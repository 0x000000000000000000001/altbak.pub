<?php
// Imperative native PHP implementation; preparation is outside the timed action.

$makeAction = function ($size) {
    return function () use ($size) {
        $xs = [];
        for ($i = 0; $i < $size; $i++) {
            $xs[$i] = ($i * 23 + 7) % 997;
        }
        return function ($count) use ($xs) {
            $ref = 0;
            for ($i = 0; $i < $count; $i++) {
                $ref = ($ref + $i * 3) % 1000003;
            }
            for ($i = 0; $i < $count; $i++) {
                $ref = ($ref + $xs[$i]) % 1000003;
            }
            $eRes = 0;
            for ($i = 0; $i < $count; $i++) {
                if ($xs[$i] < 0) {
                    $eRes = -1;
                    break;
                }
                $eRes = ($eRes + $xs[$i] * 5) % 1000003;
            }
            $effRes = 0;
            $r17 = $ref % 17;
            for ($i = 0; $i < $count; $i++) {
                $effRes = ($effRes + $xs[$i] + $r17) % 1000003;
            }
            return ($eRes + $effRes + $ref) % 1000003;
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
