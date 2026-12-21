<?php
// Imperative native PHP implementation; preparation is outside the timed action.

$makeAction = function ($_size) {
    return function () {
        return function ($count) {
            $total = 0;
            for ($r = 10; $r > 0; $r--) {
                $acc = $r;
                $state = 0;
                for ($n = $count; $n > 0; $n--) {
                    if ($state === 0) {
                        $acc = ($acc + $n) % 1000003;
                        $state = 1;
                    } elseif ($state === 1) {
                        $acc = ($acc + $n * 2 + 1) % 1000003;
                        $state = 2;
                    } else {
                        $acc = ($acc + ($n % 17) + 3) % 1000003;
                        $state = 0;
                    }
                }
                $total += $acc;
            }
            return $total;
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
