<?php
// Imperative native PHP implementation; preparation is outside the timed action.

$makeAction = function ($_size) {
    return function () {
        return function ($count) {
            $list = null;
            for ($n = $count; $n > 0; $n--) {
                $list = [($n % 1000) + 1, $list];
            }
            $total = 0;
            $idx = 0;
            while ($list !== null) {
                $total += (1 + ($idx & 1)) * $list[0];
                $next = $list[1];
                $list = $next;
                $idx++;
            }
            return $total;
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
