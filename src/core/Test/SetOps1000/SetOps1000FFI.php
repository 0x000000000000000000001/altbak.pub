<?php
// FP-style native PHP implementation; preparation is outside the timed action.

$makeAction = function ($size) {
    return function () use ($size) {
        $as = [];
        $bs = [];
        $qs = [];
        for ($i = 0; $i < $size; $i++) {
            $as[] = ($i * 37 + 11) % 1500;
            $bs[] = 500 + (($i * 43 + 7) % 1500);
            $qs[] = ($i * 29) % 2200;
        }
        return function ($count) use ($as, $bs, $qs) {
            $aSlice = $count === \count($as) ? $as : \array_slice($as, 0, $count);
            $bSlice = $count === \count($bs) ? $bs : \array_slice($bs, 0, $count);
            $qSlice = $count === \count($qs) ? $qs : \array_slice($qs, 0, $count);
            $sa = [];
            foreach ($aSlice as $x) {
                $sa[$x] = true;
            }
            $sb = [];
            foreach ($bSlice as $x) {
                $sb[$x] = true;
            }
            $su = $sa;
            foreach ($sb as $x => $_) {
                $su[$x] = true;
            }
            $si = [];
            $sd = [];
            foreach ($sa as $x => $_) {
                if (isset($sb[$x])) {
                    $si[$x] = true;
                } else {
                    $sd[$x] = true;
                }
            }
            $hits = \array_reduce($qSlice, function ($acc, $x) use ($su) {
                return isset($su[$x]) ? $acc + 1 : $acc;
            }, 0);
            $s1 = 0;
            foreach ($si as $x => $_) {
                $s1 = ($s1 + $x) % 1000003;
            }
            $s2 = 0;
            foreach ($sd as $x => $_) {
                $s2 = ($s2 + $x) % 1000003;
            }
            return ($hits * 13 + $s1 + $s2 + \count($su)) % 1000003;
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
