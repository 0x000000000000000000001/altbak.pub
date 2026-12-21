<?php
// Imperative native PHP implementation; preparation is outside the timed action.

$makeAction = function ($size) {
    return function () use ($size) {
        $sample = \str_repeat("a\u{1F600}\u{00E9}", $size) . 'z';
        $cps = \array_values(\unpack('N*', \mb_convert_encoding($sample, 'UTF-32BE', 'UTF-8')));
        return function ($_count) use ($cps) {
            $s = \mb_convert_encoding(\pack('N*', ...$cps), 'UTF-8', 'UTF-32BE');
            $decoded = \unpack('N*', \mb_convert_encoding($s, 'UTF-32BE', 'UTF-8'));
            $total = 0;
            foreach ($decoded as $cp) {
                $total += $cp;
            }
            return $total;
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
