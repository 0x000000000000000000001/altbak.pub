<?php
// Imperative native PHP implementation; preparation is outside the timed action.

$makeAction = function ($size) {
    return function () use ($size) {
        $base = (object)['a' => 10, 'b' => 'alpha', 'c' => 99, 'd' => true];
        return function ($count) use ($base) {
            $acc = 0;
            for ($i = 0; $i < $count; $i++) {
                $built = (object)[
                    'a' => $base->a + $i,
                    'b' => $base->b,
                    'count' => $base->c,
                    'extra' => $i * 3 + 1,
                    'tag' => 'v1',
                ];
                $exp = (object)[
                    'a' => $base->a + $i,
                    'b' => $base->b,
                    'count' => $base->c,
                    'extra' => $i * 3 + 1,
                    'tag' => 'v1',
                ];
                $eq = ($built->a === $exp->a && $built->b === $exp->b && $built->count === $exp->count && $built->extra === $exp->extra && $built->tag === $exp->tag) ? 1 : 0;
                $acc = ($acc + $built->a + $built->extra + $eq) % 1000003;
            }
            return $acc;
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
