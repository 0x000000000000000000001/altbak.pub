<?php
// FP-style native PHP implementation; preparation is outside the timed action.

$makeAction = function ($size) {
    return function () {
        $input = (object) [
            'a' => 1, 'b' => 2, 'c' => 3, 'd' => 4,
            'e' => 5, 'f' => 6, 'g' => 7, 'h' => 8,
        ];
        $sumRecord = function ($value) {
            return $value->a + $value->b + $value->c + $value->d
                + $value->e + $value->f + $value->g + $value->h;
        };
        $iterate = function ($f, $count, $initial) {
            $result = $initial;
            for ($i = 0; $i < $count; $i++) {
                $result = $f($result);
            }
            return $result;
        };
        $incrementLast = function ($value) {
            $next = clone $value;
            $next->h = $value->h + 1;
            return $next;
        };
        return function ($count) use ($input, $sumRecord, $iterate, $incrementLast) {
            $result = $iterate($incrementLast, $count, $input);
            return $sumRecord($result) + $sumRecord($input);
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
