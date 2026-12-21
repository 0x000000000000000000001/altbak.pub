<?php
// Imperative native PHP implementation; preparation is outside the timed action.

$makeAction = function ($_size) {
    return function () {
        return function ($count) {
            $a = 1;
            $b = 2;
            for ($i = 0; $i < $count; $i++) {
                if ($a < 0) {
                    return -1;
                }
                $na = ($a + $b + $i) % 1000003;
                $nb = ($b * 3 + $a + 1) % 1000003;
                $a = $na;
                $b = $nb;
            }
            return ($a * 7 + $b * 13) % 1000003;
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
