<?php
// Imperative native PHP implementation; preparation is outside the timed action.

$makeAction = function ($_size) {
    return function () {
        return function ($count) {
            $acc = 0;
            for ($i = 1; $i <= $count; $i++) {
                try {
                    throw new \RuntimeException('boom');
                } catch (\RuntimeException $e) {
                    $acc += $i + \strlen($e->getMessage());
                }
            }
            return $acc;
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
