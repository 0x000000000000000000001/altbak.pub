<?php
// FP-style native PHP implementation; preparation is outside the timed action.

$makeAction = function ($_size) {
    return function () {
        $catchEffect = function ($handler, $action) {
            try {
                return $action();
            } catch (\Throwable $e) {
                return $handler($e);
            }
        };
        return function ($count) use ($catchEffect) {
            $acc = 0;
            for ($i = 1; $i <= $count; $i++) {
                $len = $catchEffect(
                    function ($e) {
                        return \strlen($e->getMessage());
                    },
                    function () {
                        throw new \RuntimeException('boom');
                    }
                );
                $acc += $i + $len;
            }
            return $acc;
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
