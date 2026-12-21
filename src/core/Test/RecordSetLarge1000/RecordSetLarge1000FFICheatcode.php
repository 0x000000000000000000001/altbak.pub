<?php
// Imperative native PHP implementation; preparation is outside the timed action.

$makeAction = function ($size) {
    return function () {
        $input = (object) [
            'a' => 1, 'b' => 2, 'c' => 3, 'd' => 4,
            'e' => 5, 'f' => 6, 'g' => 7, 'h' => 8,
            'i' => 9, 'j' => 10, 'k' => 11, 'l' => 12,
            'm' => 13, 'n' => 14, 'o' => 15, 'p' => 16,
        ];
        return function ($count) use ($input) {
            $result = clone $input;
            for ($i = 0; $i < $count; $i++) {
                $result->p++;
            }
            return ($result->a + $result->b + $result->c + $result->d
                + $result->e + $result->f + $result->g + $result->h
                + $result->i + $result->j + $result->k + $result->l
                + $result->m + $result->n + $result->o + $result->p)
                + ($input->a + $input->b + $input->c + $input->d
                + $input->e + $input->f + $input->g + $input->h
                + $input->i + $input->j + $input->k + $input->l
                + $input->m + $input->n + $input->o + $input->p);
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
