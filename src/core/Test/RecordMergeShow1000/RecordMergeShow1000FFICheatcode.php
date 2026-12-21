<?php
// Imperative native PHP implementation; preparation is outside the timed action.

$makeAction = function ($_size) {
    return function () {
        $l = ['a' => 1, 'b' => 'hello', 'c' => true];
        $r = ['d' => 42, 'e' => 'world', 'f' => 7];
        return function ($count) use ($l, $r) {
            $acc = 0;
            for ($i = 0; $i < $count; $i++) {
                $m = [
                    'a' => $l['a'] + $i,
                    'b' => $l['b'],
                    'c' => $l['c'],
                    'd' => $r['d'],
                    'e' => $r['e'],
                    'f' => $r['f'] + $i,
                ];
                $cb = $m['c'] ? 'true' : 'false';
                $s = "{ a: {$m['a']}, b: \"{$m['b']}\", c: {$cb}, d: {$m['d']}, e: \"{$m['e']}\", f: {$m['f']} }";
                $acc += \strlen($s);
            }
            return $acc;
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
