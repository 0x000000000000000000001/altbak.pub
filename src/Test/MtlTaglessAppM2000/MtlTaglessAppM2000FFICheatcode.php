<?php
// Imperative native PHP implementation; preparation is outside the timed action.

$makeAction = function ($size) {
    return function () {
        $mul = 17;
        $bias = 31;
        $limit = 650;

        return function ($n) use ($mul, $bias, $limit) {
            $balance = 100;
            $feeAcc = 0;
            $txCount = 0;
            $streak = 1;

            for ($i = 0; $i < $n; $i++) {
                $amount = ($i * $mul + $bias + $txCount * 7) % 1009;
                $fee = ($amount + $streak * 3) % 41;
                if ($amount > $limit && ($i % 5) === 0) {
                    $code = ($amount - $limit) % 251;
                    $feeAcc = ($feeAcc + $code + 1) % 1000003;
                    $streak = 0;
                } else {
                    $balance = ($balance + $amount) % 1000003;
                    $feeAcc = ($feeAcc + $fee) % 1000003;
                    $txCount++;
                    if (($i % 3) === 0) {
                        $bonus = ($streak * $mul + $fee + $bias) % 97;
                        $balance = ($balance + $bonus) % 1000003;
                        $streak++;
                    }
                }
            }
            return ($balance + $feeAcc * 3 + $txCount * 7 + $streak * 13) % 1000003;
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
