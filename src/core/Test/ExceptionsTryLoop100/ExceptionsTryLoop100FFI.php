<?php
// FP-style native PHP implementation; preparation is outside the timed action.

$makeAction = function ($_size) {
    return function () {
        $tryEffect = function ($fn) {
            try {
                return (object) ['ok' => true, 'value' => $fn()];
            } catch (\Throwable $e) {
                return (object) ['ok' => false, 'error' => $e];
            }
        };
        return function ($count) use ($tryEffect) {
            $acc = 0;
            for ($i = 1; $i <= $count; $i++) {
                $res = $tryEffect(function () use ($acc, $i) {
                    return $acc + $i;
                });
                if ($res->ok) {
                    $acc = $res->value;
                }
            }
            return $acc;
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
