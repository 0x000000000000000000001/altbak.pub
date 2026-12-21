<?php
// Imperative native PHP implementation; preparation is outside the timed action.

$makeAction = function ($size) {
    return function () use ($size) {
        $input = \implode(',', \array_fill(0, $size, 'abc'));
        return function ($count) use ($size, $input) {
            $text = $count === $size ? $input : ($count > 0 ? \substr($input, 0, $count * 4 - 1) : '');
            $parts = \explode(',', $text);
            $total = \count($parts);
            foreach ($parts as $part) {
                $len = \strlen($part);
                for ($i = 0; $i < $len; ) {
                    $b0 = \ord($part[$i]);
                    if ($b0 < 0x80) {
                        $total += $b0;
                        $i++;
                    } elseif ($b0 < 0xE0) {
                        $total += (($b0 & 0x1F) << 6) | (\ord($part[$i + 1]) & 0x3F);
                        $i += 2;
                    } elseif ($b0 < 0xF0) {
                        $total += (($b0 & 0x0F) << 12) | ((\ord($part[$i + 1]) & 0x3F) << 6) | (\ord($part[$i + 2]) & 0x3F);
                        $i += 3;
                    } else {
                        $total += (($b0 & 0x07) << 18) | ((\ord($part[$i + 1]) & 0x3F) << 12) | ((\ord($part[$i + 2]) & 0x3F) << 6) | (\ord($part[$i + 3]) & 0x3F);
                        $i += 4;
                    }
                }
            }
            return $total;
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
