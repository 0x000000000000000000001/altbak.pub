<?php
// Imperative native PHP implementation; preparation is outside the timed action.

$makeAction = function ($size) {
    return function () {
        $input = (object) ['a' => 1, 'b' => 2];
        return function ($count) use ($input) {
            $result = clone $input;
            for ($i = 0; $i < $count; $i++) {
                $result->b++;
            }
            return ($result->a + $result->b) + ($input->a + $input->b);
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
