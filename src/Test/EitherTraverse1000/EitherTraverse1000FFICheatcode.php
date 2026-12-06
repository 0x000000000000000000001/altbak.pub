<?php
// Imperative native PHP implementation; preparation is outside the timed action.

$makeAction = function ($size) {
    return function () use ($size) {
        $xs = [];
        for ($i = 0; $i < $size; $i++) {
            $xs[] = $i + 1;
        }
        return function ($count) use ($xs) {
            $out1 = [];
            $ok1 = true;
            for ($i = 0; $i < $count; $i++) {
                $v = $xs[$i];
                if ($v > 2000) {
                    $ok1 = false;
                    break;
                }
                $out1[] = $v * 3 + 1;
            }
            $s1 = -1;
            if ($ok1) {
                $s1 = 0;
                for ($i = 0; $i < $count; $i++) {
                    $s1 = ($s1 + $out1[$i]) % 1000003;
                }
            }
            $ok2 = true;
            for ($i = 0; $i < $count; $i++) {
                if ($xs[$i] > 950) {
                    $ok2 = false;
                    break;
                }
            }
            return $s1 + ($ok2 ? $count : 77);
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
