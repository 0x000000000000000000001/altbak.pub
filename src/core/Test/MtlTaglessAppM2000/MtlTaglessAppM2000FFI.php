<?php
// FP-style native PHP implementation (monadic AppM combinators); preparation is outside the timed action.

$makeAction = function ($size) {
    return function () {
        $cfg0 = (object)['mul' => 17, 'bias' => 31, 'limit' => 650];
        $st0 = (object)['balance' => 100, 'feeAcc' => 0, 'txCount' => 0, 'streak' => 1];

        $pure = function ($a) {
            return function ($cfg, $st) use ($a) {
                return (object)['ok' => true, 'err' => 0, 'val' => $a, 'state' => $st];
            };
        };

        $bind = function ($m, $f) {
            return function ($cfg, $st) use ($m, $f) {
                $r = $m($cfg, $st);
                if (!$r->ok) {
                    return (object)['ok' => false, 'err' => $r->err, 'val' => null, 'state' => null];
                }
                return $f($r->val)($cfg, $r->state);
            };
        };

        $ask = function () {
            return function ($cfg, $st) {
                return (object)['ok' => true, 'err' => 0, 'val' => $cfg, 'state' => $st];
            };
        };

        $get = function () {
            return function ($cfg, $st) {
                return (object)['ok' => true, 'err' => 0, 'val' => $st, 'state' => $st];
            };
        };

        $put = function ($next) {
            return function ($cfg, $st) use ($next) {
                return (object)['ok' => true, 'err' => 0, 'val' => null, 'state' => $next];
            };
        };

        $modify = function ($f) {
            return function ($cfg, $st) use ($f) {
                return (object)['ok' => true, 'err' => 0, 'val' => null, 'state' => $f($st)];
            };
        };

        $fail = function ($e) {
            return function ($cfg, $st) use ($e) {
                return (object)['ok' => false, 'err' => $e, 'val' => null, 'state' => null];
            };
        };

        $catch = function ($m, $handler) {
            return function ($cfg, $st) use ($m, $handler) {
                $r = $m($cfg, $st);
                if ($r->ok) {
                    return $r;
                }
                return $handler($r->err)($cfg, $st);
            };
        };

        $applyBonus = function ($delta) use ($bind, $ask, $get, $put) {
            return $bind($ask(), function ($cfg) use ($delta, $bind, $get, $put) {
                return $bind($get(), function ($st) use ($cfg, $delta, $put) {
                    $bonus = ($st->streak * $cfg->mul + $delta + $cfg->bias) % 97;
                    return $put((object)[
                        'balance' => ($st->balance + $bonus) % 1000003,
                        'feeAcc' => $st->feeAcc,
                        'txCount' => $st->txCount,
                        'streak' => $st->streak + 1,
                    ]);
                });
            });
        };

        $stepTx = function ($i) use ($bind, $ask, $get, $modify, $fail, $applyBonus, $pure) {
            return $bind($ask(), function ($cfg) use ($i, $bind, $get, $modify, $fail, $applyBonus, $pure) {
                return $bind($get(), function ($st) use ($i, $cfg, $bind, $modify, $fail, $applyBonus, $pure) {
                    $amount = ($i * $cfg->mul + $cfg->bias + $st->txCount * 7) % 1009;
                    $fee = ($amount + $st->streak * 3) % 41;
                    return $bind($modify(function ($s) use ($amount, $fee) {
                        return (object)[
                            'balance' => ($s->balance + $amount) % 1000003,
                            'feeAcc' => ($s->feeAcc + $fee) % 1000003,
                            'txCount' => $s->txCount + 1,
                            'streak' => $s->streak,
                        ];
                    }), function () use ($i, $cfg, $amount, $fee, $fail, $applyBonus, $pure) {
                        if ($amount > $cfg->limit && ($i % 5) === 0) {
                            return $fail(($amount - $cfg->limit) % 251);
                        }
                        if (($i % 3) === 0) {
                            return $applyBonus($fee);
                        }
                        return $pure(null);
                    });
                });
            });
        };

        return function ($n) use ($cfg0, $st0, $catch, $stepTx, $modify) {
            $st = $st0;
            for ($i = 0; $i < $n; $i++) {
                $act = $catch($stepTx($i), function ($code) use ($modify) {
                    return $modify(function ($s) use ($code) {
                        return (object)[
                            'balance' => $s->balance,
                            'feeAcc' => ($s->feeAcc + $code + 1) % 1000003,
                            'txCount' => $s->txCount,
                            'streak' => 0,
                        ];
                    });
                });
                $r = $act($cfg0, $st);
                if (!$r->ok) {
                    return $r->err;
                }
                $st = $r->state;
            }
            return ($st->balance + $st->feeAcc * 3 + $st->txCount * 7 + $st->streak * 13) % 1000003;
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
