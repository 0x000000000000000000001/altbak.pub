<?php
// FP-style native PHP implementation; preparation is outside the timed action.

$makeAction = function ($size) {
    return function () use ($size) {
        $base = (object)['a' => 10, 'b' => 'alpha', 'c' => 99, 'd' => true];
        return function ($count) use ($base) {
            $acc = 0;
            for ($i = 0; $i < $count; $i++) {
                $r = clone $base;
                $r->tag = 'v1';
                unset($r->d);
                $r->count = $r->c;
                unset($r->c);
                $r->a = $r->a + $i;
                $r->extra = $i * 3 + 1;
                $exp = (object)[
                    'a' => $base->a + $i,
                    'b' => $base->b,
                    'count' => $base->c,
                    'extra' => $i * 3 + 1,
                    'tag' => 'v1',
                ];
                $eq = ($r->a === $exp->a && $r->b === $exp->b && $r->count === $exp->count && $r->extra === $exp->extra && $r->tag === $exp->tag) ? 1 : 0;
                $acc = ($acc + $r->a + $r->extra + $eq) % 1000003;
            }
            return $acc;
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
