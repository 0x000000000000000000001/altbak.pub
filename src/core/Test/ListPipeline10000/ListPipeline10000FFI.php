<?php
// FP-style native PHP implementation; preparation is outside the timed action.

$makeAction = function ($size) {
    return function () use ($size) {
        $rev = function ($xs) {
            $r = null;
            while ($xs !== null) {
                $r = (object)['h' => $xs->h, 't' => $r];
                $xs = $xs->t;
            }
            return $r;
        };
        return function ($count) use ($rev) {
            $xs = null;
            for ($k = $count; $k > 0; $k--) {
                $xs = (object)['h' => $k, 't' => $xs];
            }
            $ev = null;
            for ($p = $xs; $p !== null; $p = $p->t) {
                if (($p->h % 2) === 0) {
                    $ev = (object)['h' => $p->h, 't' => $ev];
                }
            }
            $ev = $rev($ev);
            $mp = null;
            for ($p = $ev; $p !== null; $p = $p->t) {
                $mp = (object)['h' => ($p->h * 3 + 1) % 1000003, 't' => $mp];
            }
            $fwd = $rev($mp);
            $acc = 0;
            for ($a = $fwd, $b = $mp; $a !== null && $b !== null; $a = $a->t, $b = $b->t) {
                $acc = ($acc + (($a->h + $b->h) % 1000003)) % 1000003;
            }
            return $acc;
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
