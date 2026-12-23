<?php
// Imperative native PHP implementation; preparation is outside the timed action.

$makeAction = function ($size) {
    return function () use ($size) {
        $as = [];
        $bs = [];
        $qs = [];
        for ($i = 0; $i < $size; $i++) {
            $as[$i] = ($i * 37 + 11) % 1500;
            $bs[$i] = 500 + (($i * 43 + 7) % 1500);
            $qs[$i] = ($i * 29) % 2200;
        }
        return function ($count) use ($as, $bs, $qs) {
            $sa = \array_fill(0, 2200, 0);
            $sb = \array_fill(0, 2200, 0);
            for ($i = 0; $i < $count; $i++) {
                $sa[$as[$i]] = 1;
                $sb[$bs[$i]] = 1;
            }
            $suSize = 0;
            $s1 = 0;
            $s2 = 0;
            for ($x = 0; $x < 2200; $x++) {
                $inA = $sa[$x];
                $inB = $sb[$x];
                if ($inA || $inB) {
                    $suSize++;
                }
                if ($inA) {
                    if ($inB) {
                        $s1 = ($s1 + $x) % 1000003;
                    } else {
                        $s2 = ($s2 + $x) % 1000003;
                    }
                }
            }
            $hits = 0;
            for ($i = 0; $i < $count; $i++) {
                $x = $qs[$i];
                if ($sa[$x] || $sb[$x]) {
                    $hits++;
                }
            }
            return ($hits * 13 + $s1 + $s2 + $suSize) % 1000003;
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
