<?php
// FP-style native PHP implementation; preparation is outside the timed action.

$makeAction = function ($size) {
    return function () use ($size) {
        $inputs = [];
        for ($i = 0; $i < $size; $i++) {
            $inputs[] = 'user_' . $i . ' sent msg_' . (($i * 17) % 99) . ' with code_' . (($i * 31) % 500);
        }
        $rx = '/([a-z]+)_([0-9]+)/';
        return function ($count) use ($inputs, $rx) {
            $slice = $count === \count($inputs) ? $inputs : \array_slice($inputs, 0, $count);
            return \array_reduce($slice, function ($acc, $s) use ($rx) {
                $out = \preg_replace_callback($rx, function ($m) {
                    return '[' . $m[1] . ':' . $m[2] . ']';
                }, $s);
                return ($acc + \strlen($out)) % 1000003;
            }, 0);
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
