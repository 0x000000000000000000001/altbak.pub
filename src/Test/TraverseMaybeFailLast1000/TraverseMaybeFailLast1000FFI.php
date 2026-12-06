<?php
// FP-style native PHP implementation; preparation is outside the timed action.

$makeAction = function ($size) {
    return function () use ($size) {
        $input = [];
        for ($i = 0; $i < $size; $i++) {
            $input[] = $i + 1;
        }
        $weightedChecksum = function ($values) {
            $total = 0;
            $index = 0;
            foreach ($values as $value) {
                $total += (1 + ($index % 2)) * $value;
                $index++;
            }
            return $total;
        };
        // Preserve the Array Traversable split/concat structure and eager callbacks.
        $just = function ($value) {
            return (object) ['value' => $value];
        };
        $mapMaybe = function ($f, $value) use ($just) {
            return $value === null ? null : $just($f($value->value));
        };
        $applyMaybe = function ($f, $value) use ($just) {
            return ($f === null || $value === null) ? null : $just(($f->value)($value->value));
        };
        $array1 = function ($a) {
            return [$a];
        };
        $array2 = function ($a) {
            return function ($b) use ($a) {
                return [$a, $b];
            };
        };
        $array3 = function ($a) {
            return function ($b) use ($a) {
                return function ($c) use ($a, $b) {
                    return [$a, $b, $c];
                };
            };
        };
        $concat2 = function ($xs) {
            return function ($ys) use ($xs) {
                return \array_merge($xs, $ys);
            };
        };
        $traverseMaybe = function ($values, $callback) use ($just, $mapMaybe, $applyMaybe, $array1, $array2, $array3, $concat2) {
            $go = function ($bottom, $top) use (&$go, $values, $callback, $just, $mapMaybe, $applyMaybe, $array1, $array2, $array3, $concat2) {
                switch ($top - $bottom) {
                    case 0:
                        return $just([]);
                    case 1:
                        return $mapMaybe($array1, $callback($values[$bottom]));
                    case 2:
                        return $applyMaybe(
                            $mapMaybe($array2, $callback($values[$bottom])),
                            $callback($values[$bottom + 1])
                        );
                    case 3:
                        return $applyMaybe(
                            $applyMaybe(
                                $mapMaybe($array3, $callback($values[$bottom])),
                                $callback($values[$bottom + 1])
                            ),
                            $callback($values[$bottom + 2])
                        );
                    default:
                        $pivot = $bottom + \intdiv($top - $bottom, 4) * 2;
                        return $applyMaybe(
                            $mapMaybe($concat2, $go($bottom, $pivot)),
                            $go($pivot, $top)
                        );
                }
            };
            return $go(0, \count($values));
        };
        return function ($count) use ($input, $weightedChecksum, $just, $traverseMaybe) {
            $slice = $count === \count($input) ? $input : \array_slice($input, 0, $count);
            $rejected = $count;
            $result = $traverseMaybe($slice, function ($value) use ($rejected, $just) {
                return $value === $rejected ? null : $just($value + 1);
            });
            return $result === null ? -1 : $weightedChecksum($result->value);
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
