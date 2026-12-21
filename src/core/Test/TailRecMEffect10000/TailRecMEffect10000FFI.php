<?php
// FP-style native PHP implementation; preparation is outside the timed action.

$makeAction = function ($size) {
    return function () use ($size) {
        return function ($count) {
            $ref = (object)['v' => 1];
            $step = function ($i) use ($count, $ref) {
                if ($i >= $count) {
                    return (object)['done' => true, 'val' => $ref->v];
                }
                $ref->v = ($ref->v * 3 + $i + 7) % 1000003;
                return (object)['done' => false, 'next' => $i + 1];
            };
            $cur = 0;
            for (;;) {
                $r = $step($cur);
                if ($r->done) {
                    return $r->val;
                }
                $cur = $r->next;
            }
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
