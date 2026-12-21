<?php
// FP-style native PHP implementation; preparation is outside the timed action.

$makeAction = function ($_size) {
    return function () {
        $l = ['a' => 1, 'b' => 'hello', 'c' => true];
        $r = ['d' => 42, 'e' => 'world', 'f' => 7];
        $showRec = function ($m) {
            return '{ a: ' . $m['a']
                . ', b: ' . \json_encode($m['b'])
                . ', c: ' . ($m['c'] ? 'true' : 'false')
                . ', d: ' . $m['d']
                . ', e: ' . \json_encode($m['e'])
                . ', f: ' . $m['f'] . ' }';
        };
        return function ($count) use ($l, $r, $showRec) {
            $acc = 0;
            for ($i = 0; $i < $count; $i++) {
                $merged = \array_merge($l, ['a' => $l['a'] + $i], $r, ['f' => $r['f'] + $i]);
                $acc += \strlen($showRec($merged));
            }
            return $acc;
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
