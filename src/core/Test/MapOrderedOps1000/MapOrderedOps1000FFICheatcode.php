<?php
// Imperative native PHP implementation; preparation is outside the timed action.

$makeAction = function ($size) {
    return function () use ($size) {
        $keys = [];
        $vals = [];
        $queries = [];
        $delCount = $size >> 2;
        $deletes = [];
        for ($i = 0; $i < $size; $i++) {
            $k = ($i * 7919 + 104729) % 100003;
            $keys[] = $k;
            $vals[] = $i + 1;
            $queries[] = ($i & 1) === 0 ? $k : ((($i + $size) * 7919 + 104729) % 100003);
        }
        for ($i = 0; $i < $delCount; $i++) {
            $deletes[] = (($i * 4) * 7919 + 104729) % 100003;
        }
        return function ($_count) use ($size, $delCount, $keys, $vals, $queries, $deletes) {
            $m = [];
            for ($i = 0; $i < $size; $i++) {
                $m[$keys[$i]] = $vals[$i];
            }
            $lsum = 0;
            for ($i = 0; $i < $size; $i++) {
                $q = $queries[$i];
                if (isset($m[$q])) {
                    $lsum += $m[$q];
                }
            }
            for ($i = 0; $i < $delCount; $i++) {
                unset($m[$deletes[$i]]);
            }
            $rsum = 0;
            foreach ($m as $v) {
                $rsum += $v;
            }
            return $lsum + $rsum + \count($m);
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
