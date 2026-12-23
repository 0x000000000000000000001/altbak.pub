<?php
// Imperative native PHP implementation; preparation is outside the timed action.

$makeAction = function ($size) {
    return function () use ($size) {
        $inputs = [];
        for ($i = 0; $i < $size; $i++) {
            $inputs[$i] = 'user_' . $i . ' sent msg_' . (($i * 17) % 99) . ' with code_' . (($i * 31) % 500);
        }
        $rx = '/([a-z]+)_([0-9]+)/';
        return function ($count) use ($inputs, $rx) {
            $acc = 0;
            for ($i = 0; $i < $count; $i++) {
                $out = \preg_replace($rx, '[$1:$2]', $inputs[$i]);
                $acc = ($acc + \strlen($out)) % 1000003;
            }
            return $acc;
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
