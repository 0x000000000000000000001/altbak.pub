<?php
// Imperative native PHP implementation; preparation is outside the timed action.

$makeAction = function ($size) {
    return function () {
        $input = (object) [
            'a' => 1, 'b' => 2, 'c' => 3, 'd' => 4,
            'e' => 5, 'f' => 6, 'g' => 7, 'h' => 8,
        ];
        return function ($count) use ($input) {
            $result = clone $input;
            for ($i = 0; $i < $count; $i++) {
                $result->h++;
            }
            return ($result->a + $result->b + $result->c + $result->d
                + $result->e + $result->f + $result->g + $result->h)
                + ($input->a + $input->b + $input->c + $input->d
                + $input->e + $input->f + $input->g + $input->h);
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
