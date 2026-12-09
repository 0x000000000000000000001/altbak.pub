<?php
// Imperative native PHP implementation; preparation is outside the timed action.

$makeAction = function ($size) {
    return function () use ($size) {
        $names = [];
        for ($i = 0; $i < $size; $i++) {
            $names[$i] = ($i % 7 === 0) ? ('item_' . $i . '\\"ok') : ('item_' . $i);
        }
        $escMap = ['\\' => '\\\\', '"' => '\\"', "\n" => '\\n'];

        return function ($count) use ($names, $escMap) {
            $out = '[';
            for ($i = 0; $i < $count; $i++) {
                if ($i > 0) {
                    $out .= ',';
                }
                $out .= '{"id":' . $i
                    . ',"name":"' . \strtr($names[$i], $escMap) . '"'
                    . ',"active":' . (($i & 1) === 0 ? 'true' : 'false')
                    . ',"tags":[' . ($i % 5) . ',' . (($i * 3) % 11) . ','
                    . (($i & 3) === 0 ? 'null' : '"std"')
                    . ']}';
            }
            $out .= ']';
            $len = \strlen($out);
            $h = 0;
            for ($i = 0; $i < $len; $i++) {
                $h = ($h * 31 + \ord($out[$i])) % 1000003;
            }
            return ($len * 17 + $h) % 1000003;
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
