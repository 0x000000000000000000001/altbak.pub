<?php
// FP-style native PHP implementation; preparation is outside the timed action.

$makeAction = function ($size) {
    return function () use ($size) {
        $xs = [];
        for ($i = 0; $i < $size; $i++) {
            $xs[] = ($i * 23 + 7) % 997;
        }
        return function ($count) use ($xs) {
            $slice = $count === \count($xs) ? $xs : \array_slice($xs, 0, $count);
            $ref = (object)['v' => 0];
            for ($i = 0; $i < $count; $i++) {
                $ref->v = ($ref->v + $i * 3) % 1000003;
            }
            \array_walk($slice, function ($x) use ($ref) {
                $ref->v = ($ref->v + $x) % 1000003;
            });
            $eRes = 0;
            foreach ($slice as $x) {
                if ($x < 0) {
                    $eRes = -1;
                    break;
                }
                $eRes = ($eRes + $x * 5) % 1000003;
            }
            $effRes = \array_reduce($slice, function ($acc, $x) use ($ref) {
                return ($acc + $x + ($ref->v % 17)) % 1000003;
            }, 0);
            return ($eRes + $effRes + $ref->v) % 1000003;
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
