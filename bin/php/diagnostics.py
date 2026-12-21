#!/usr/bin/env python3
"""Build, validate, and measure the 3 PHP diagnostic benchmarks (pure, ffi, fficc).

Suites:
  - ArrayIndexing: boxed 16384-element array, 8,388,608 accesses, 10 batches, 3 processes (seeds 5, 13, 29)
  - JsonDecoding: 17-case corpus (5 timed), combined phase min of 5 passes after 2 warmups, 3 processes
  - JsonTypedAst: 12-module fixture12 corpus, combined phase min of 5 passes after 2 warmups, 3 processes
"""
import argparse
import gzip
import hashlib
import json
import os
from pathlib import Path
import shutil
import statistics
import subprocess
import sys

sys.dont_write_bytecode = True
ROOT = Path(__file__).resolve().parents[2]
HTDOCS = ROOT.parent
PHPURS = HTDOCS / 'phpurs/phpurs/bin/phpurs'
PBO_PHPURS = (
    HTDOCS / 'purescript-backend-optimizer-phpurs'
    if (HTDOCS / 'purescript-backend-optimizer-phpurs').is_dir()
    else HTDOCS / 'purescript-backend-optimizer'
)
GOPURS_CODECS = HTDOCS / 'gopurs/gopurs-argonaut-codecs'

PHP_FLAGS = [
    '-d', 'xdebug.mode=off',
    '-d', 'memory_limit=1G',
    '-d', 'opcache.enable_cli=1',
    '-d', 'opcache.file_update_protection=0',
    '-d', 'opcache.jit_buffer_size=128M',
    '-d', 'opcache.jit=1254',
    '-d', 'opcache.jit_max_root_traces=8192',
    '-d', 'opcache.jit_max_exit_counters=32767',
]

# General PHP Argonaut schema-plan FFI mirroring gopurs-argonaut-codecs Record.go / Parser.go.
CODECS_PARSER_PHP = r'''<?php
$exports['textDecoderABI1'] = 1;
$exports['streamDecoderABI1'] = 1;
$exports['streamDecoderABI2'] = 1;
$exports['decodeJsonStringImpl'] = function ($_abi, $fallback, $decoder, $text) {
    if ($decoder instanceof \Data\Argonaut\Decode\Internal\Record\PhpursArgonautDecoder) {
        $decoded = \json_decode($text);
        if (\json_last_error() !== JSON_ERROR_NONE) {
            return $decoder->support->mkLeft(($decoder->support->typeMismatch)('JSON'));
        }
        return $decoder->decodeTop($decoded);
    }
    return $fallback($text);
};
return $exports;
'''

CODECS_RECORD_PHP = r'''<?php
if (!\class_exists(__NAMESPACE__ . '\\PhpursArgonautSupport', false)) {
    final class PhpursArgonautSupport {
        public $atKey;
        public $missingValue;
        public $typeMismatch;
        public $named;
        public $atIndex;
        public $leftOf;
        public $nothing;
        public $just;
        public $isRight;
        public $rightValue;
        public $left;
        public $right;
        public ?string $justClass = null;
        public ?string $rightClass = null;
        public ?string $leftClass = null;

        public function __construct($support, $left = null, $right = null, $isRight = null, $rightValue = null, $nothing = null, $just = null) {
            $this->atKey = $support->atKey;
            $this->missingValue = $support->missingValue;
            $this->typeMismatch = $support->typeMismatch;
            $this->named = $support->named;
            $this->atIndex = $support->atIndex;
            $this->leftOf = $support->leftOf;
            $this->nothing = $nothing ?? $support->nothing;
            $this->just = $just ?? $support->just;
            $this->isRight = $isRight ?? $support->isRight;
            $this->rightValue = $rightValue ?? $support->rightValue;
            $this->left = $left ?? $support->left;
            $this->right = $right ?? $support->right;
            $probeJust = ($this->just)(0);
            if (\is_object($probeJust) && \property_exists($probeJust, 'value0') && $probeJust->value0 === 0) {
                $this->justClass = \get_class($probeJust);
            }
            $probeRight = ($this->right)(0);
            if (\is_object($probeRight) && \property_exists($probeRight, 'value0') && $probeRight->value0 === 0) {
                $this->rightClass = \get_class($probeRight);
            }
            $probeLeft = ($this->left)($this->missingValue);
            if (\is_object($probeLeft) && \property_exists($probeLeft, 'value0') && $probeLeft->value0 === $this->missingValue) {
                $this->leftClass = \get_class($probeLeft);
            }
        }

        public function mkJust($v) {
            $c = $this->justClass;
            return $c !== null ? new $c($v) : ($this->just)($v);
        }

        public function mkRight($v) {
            $c = $this->rightClass;
            return $c !== null ? new $c($v) : ($this->right)($v);
        }

        public function mkLeft($e) {
            $c = $this->leftClass;
            return $c !== null ? new $c($e) : ($this->left)($e);
        }
    }

    final class PhpursArgonautKind {
        public const JSON = 0;
        public const INT = 1;
        public const NUMBER = 2;
        public const STRING = 3;
        public const BOOLEAN = 4;
        public const MAYBE = 5;
        public const ARRAY = 6;
        public const RECORD = 7;

        public function __construct(
            public int $tag,
            public ?self $inner = null,
            public ?PhpursArgonautRecordPlan $plan = null,
            public $custom = null,
        ) {}

        public function decodeValue(PhpursArgonautSupport $sup, $raw, &$err) {
            switch ($this->tag) {
                case self::JSON:
                    return $raw;
                case self::INT:
                    if (\is_int($raw)) {
                        if ($raw >= -2147483648 && $raw <= 2147483647) {
                            return $raw;
                        }
                        $err = ($sup->typeMismatch)('Integer');
                        return null;
                    }
                    if (\is_float($raw)) {
                        if (\is_finite($raw) && \floor($raw) === $raw && $raw >= -2147483648.0 && $raw <= 2147483647.0) {
                            return (int) $raw;
                        }
                        $err = ($sup->typeMismatch)('Integer');
                        return null;
                    }
                    $err = ($sup->typeMismatch)('Number');
                    return null;
                case self::NUMBER:
                    if (\is_float($raw)) {
                        return $raw;
                    }
                    if (\is_int($raw)) {
                        return (float) $raw;
                    }
                    $err = ($sup->typeMismatch)('Number');
                    return null;
                case self::STRING:
                    if (\is_string($raw)) {
                        return $raw;
                    }
                    $err = ($sup->typeMismatch)('String');
                    return null;
                case self::BOOLEAN:
                    if (\is_bool($raw)) {
                        return $raw;
                    }
                    $err = ($sup->typeMismatch)('Boolean');
                    return null;
                case self::MAYBE:
                    if ($raw === null || (\is_object($raw) && !($raw instanceof \stdClass) && $raw instanceof \JsonSerializable)) {
                        return $sup->nothing;
                    }
                    if ($this->inner !== null) {
                        $v = $this->inner->decodeValue($sup, $raw, $err);
                        if ($err !== null) {
                            return null;
                        }
                        $jc = $sup->justClass;
                        return $jc !== null ? new $jc($v) : ($sup->just)($v);
                    }
                    $res = ($this->custom)($raw);
                    $rc = $sup->rightClass;
                    if ($rc !== null) {
                        if ($res instanceof $rc) {
                            $jc = $sup->justClass;
                            return $jc !== null ? new $jc($res->value0) : ($sup->just)($res->value0);
                        }
                        $lc = $sup->leftClass;
                        $err = ($lc !== null && $res instanceof $lc) ? $res->value0 : ($sup->leftOf)($res);
                        return null;
                    }
                    if (($sup->isRight)($res)) {
                        return $sup->mkJust(($sup->rightValue)($res));
                    }
                    $err = ($sup->leftOf)($res);
                    return null;
                case self::ARRAY:
                    if (!\is_array($raw) || !\array_is_list($raw)) {
                        $err = ($sup->typeMismatch)('Array');
                        return null;
                    }
                    $n = \count($raw);
                    $out = [];
                    $inner = $this->inner;
                    if ($inner !== null) {
                        for ($i = 0; $i < $n; $i++) {
                            $ferr = null;
                            $v = $inner->decodeValue($sup, $raw[$i], $ferr);
                            if ($ferr !== null) {
                                $err = ($sup->named)('Array', ($sup->atIndex)($i, $ferr));
                                return null;
                            }
                            $out[] = $v;
                        }
                        return $out;
                    }
                    $custom = $this->custom;
                    $rc = $sup->rightClass;
                    $lc = $sup->leftClass;
                    for ($i = 0; $i < $n; $i++) {
                        $res = $custom($raw[$i]);
                        if ($rc !== null) {
                            if ($res instanceof $rc) {
                                $out[] = $res->value0;
                                continue;
                            }
                            $ferr = ($lc !== null && $res instanceof $lc) ? $res->value0 : ($sup->leftOf)($res);
                            $err = ($sup->named)('Array', ($sup->atIndex)($i, $ferr));
                            return null;
                        }
                        if (($sup->isRight)($res)) {
                            $out[] = ($sup->rightValue)($res);
                        } else {
                            $err = ($sup->named)('Array', ($sup->atIndex)($i, ($sup->leftOf)($res)));
                            return null;
                        }
                    }
                    return $out;
                case self::RECORD:
                    if ($raw instanceof \stdClass) {
                        return $this->plan->decodeObj($raw, $err);
                    }
                    if (\is_array($raw) && !\array_is_list($raw)) {
                        return $this->plan->decodeObj((object) $raw, $err);
                    }
                    $err = ($sup->typeMismatch)('Object');
                    return null;
            }
            $err = ($sup->typeMismatch)('Unknown');
            return null;
        }
    }

    final class PhpursArgonautRecordPlan {
        public PhpursArgonautSupport $support;
        public array $fields;

        public function __construct(PhpursArgonautSupport $support, array $fields) {
            $this->support = $support;
            $this->fields = $fields;
        }

        public function decodeObj(\stdClass $obj, &$err): ?\stdClass {
            $sup = $this->support;
            $rec = new \stdClass();
            foreach ($this->fields as $f) {
                $key = $f[0];
                $ek = $f[1];
                $kind = $f[3];
                if ($kind !== null) {
                    if (isset($obj->$ek)) {
                        $raw = $obj->$ek;
                        $present = true;
                    } elseif (\property_exists($obj, $ek)) {
                        $raw = $obj->$ek;
                        $present = true;
                    } else {
                        $present = false;
                        $raw = null;
                    }
                    if (!$present) {
                        if ($kind->tag === PhpursArgonautKind::MAYBE) {
                            $rec->$key = $sup->nothing;
                            continue;
                        }
                        $err = ($sup->atKey)($key, $sup->missingValue);
                        return null;
                    }
                    $ferr = null;
                    $val = $kind->decodeValue($sup, $raw, $ferr);
                    if ($ferr !== null) {
                        $err = ($sup->atKey)($key, $ferr);
                        return null;
                    }
                    $rec->$key = $val;
                } else {
                    $res = ($f[2])($key, $obj);
                    $rc = $sup->rightClass;
                    if ($rc !== null) {
                        if ($res instanceof $rc) {
                            $rec->$key = $res->value0;
                            continue;
                        }
                        $lc = $sup->leftClass;
                        $err = ($lc !== null && $res instanceof $lc) ? $res->value0 : ($sup->leftOf)($res);
                        return null;
                    }
                    if (($sup->isRight)($res)) {
                        $rec->$key = ($sup->rightValue)($res);
                    } else {
                        $err = ($sup->leftOf)($res);
                        return null;
                    }
                }
            }
            return $rec;
        }

        public function decodeDirect($object) {
            if (!($object instanceof \stdClass)) {
                if (\is_array($object) && !\array_is_list($object)) {
                    $object = (object) $object;
                } else {
                    return $this->support->mkLeft(($this->support->typeMismatch)('Object'));
                }
            }
            $err = null;
            $rec = $this->decodeObj($object, $err);
            if ($err !== null) {
                return $this->support->mkLeft($err);
            }
            return $this->support->mkRight($rec);
        }

        public function __invoke($object, $proxy = null) {
            if (\func_num_args() < 2) {
                return function ($proxy) use ($object) {
                    return $this->decodeDirect($object);
                };
            }
            return $this->decodeDirect($object);
        }
    }

    final class PhpursArgonautDecoder {
        public function __construct(
            public PhpursArgonautKind $kind,
            public PhpursArgonautSupport $support,
            public $fallback,
        ) {}

        public function decodeTop($json) {
            $err = null;
            $val = $this->kind->decodeValue($this->support, $json, $err);
            if ($err !== null) {
                return $this->support->mkLeft($err);
            }
            return $this->support->mkRight($val);
        }

        public function __invoke($json) {
            return $this->decodeTop($json);
        }
    }

    final class PhpursArgonautTagged {
        public function __construct(
            public PhpursArgonautKind $kind,
            public PhpursArgonautSupport $support,
            public $impl,
        ) {}

        public function __invoke(...$args) {
            return ($this->impl)(...$args);
        }
    }

    final class PhpursArgonautObjDecoder {
        public function __construct(
            public $fallback,
            public $right,
        ) {}

        public function __invoke($json) {
            if ($json instanceof \stdClass) {
                return \class_exists(\Data\Either\Data_Either_Right::class, false)
                    ? new \Data\Either\Data_Either_Right(clone $json)
                    : ($this->right)(clone $json);
            }
            return ($this->fallback)($json);
        }
    }
}

$_supportCache = null;
$_getSupport = function ($support) use (&$_supportCache) {
    if ($_supportCache !== null) {
        return $_supportCache;
    }
    $_supportCache = new PhpursArgonautSupport($support);
    return $_supportCache;
};

$_kindOf = function ($decoder) {
    if ($decoder instanceof PhpursArgonautDecoder || $decoder instanceof PhpursArgonautTagged) {
        return [$decoder->kind, $decoder->support];
    }
    if ($decoder instanceof PhpursArgonautRecordPlan) {
        return [new PhpursArgonautKind(PhpursArgonautKind::RECORD, null, $decoder), $decoder->support];
    }
    return null;
};

$_getFieldDirect = function ($fallback, $decoder, $obj, $key, $optional, $nullable) {
    if (!($decoder instanceof PhpursArgonautDecoder) || !($obj instanceof \stdClass)) {
        return $fallback($decoder, $obj, $key);
    }
    $sup = $decoder->support;
    $ek = ($key !== '' && ($key[0] === "\0" || $key[0] === "\x01")) ? "\x01" . $key : $key;
    if (isset($obj->$ek)) {
        $raw = $obj->$ek;
        $present = true;
    } elseif (\property_exists($obj, $ek)) {
        $raw = $obj->$ek;
        $present = true;
    } else {
        $present = false;
        $raw = null;
    }
    if (!$present || ($nullable && ($raw === null || (\is_object($raw) && !($raw instanceof \stdClass) && $raw instanceof \JsonSerializable)))) {
        if ($optional) {
            return $sup->mkRight($sup->nothing);
        }
        return $sup->mkLeft(($sup->atKey)($key, $sup->missingValue));
    }
    $err = null;
    $val = $decoder->kind->decodeValue($sup, $raw, $err);
    if ($err !== null) {
        return $sup->mkLeft(($sup->atKey)($key, $err));
    }
    return $sup->mkRight($optional ? $sup->mkJust($val) : $val);
};

$exports['recordNilImpl'] = function ($left, $support, $right) {
    return new PhpursArgonautRecordPlan(new PhpursArgonautSupport($support, $left, $right), []);
};
$exports['recordConsImpl'] = function ($reflect, $step, $tail, $fallback, $isRight, $rightValue, $right, $left, $support, $nothing, $just) use ($_kindOf) {
    if (!($tail instanceof PhpursArgonautRecordPlan)) {
        return $fallback;
    }
    $key = $reflect(1);
    $ek = ($key !== '' && ($key[0] === "\0" || $key[0] === "\x01")) ? "\x01" . $key : $key;
    $info = $_kindOf($step);
    $kind = $info !== null ? $info[0] : null;
    $fields = \array_merge([[$key, $ek, $step, $kind]], $tail->fields);
    $sup = new PhpursArgonautSupport($support, $left, $right, $isRight, $rightValue, $nothing, $just);
    return new PhpursArgonautRecordPlan($sup, $fields);
};
$exports['typedInt'] = function ($support, $decoder) use ($_getSupport) { return new PhpursArgonautDecoder(new PhpursArgonautKind(PhpursArgonautKind::INT), $_getSupport($support), $decoder); };
$exports['typedJson'] = function ($support, $decoder) use ($_getSupport) { return new PhpursArgonautDecoder(new PhpursArgonautKind(PhpursArgonautKind::JSON), $_getSupport($support), $decoder); };
$exports['typedNumber'] = function ($support, $decoder) use ($_getSupport) { return new PhpursArgonautDecoder(new PhpursArgonautKind(PhpursArgonautKind::NUMBER), $_getSupport($support), $decoder); };
$exports['typedString'] = function ($support, $decoder) use ($_getSupport) { return new PhpursArgonautDecoder(new PhpursArgonautKind(PhpursArgonautKind::STRING), $_getSupport($support), $decoder); };
$exports['typedBoolean'] = function ($support, $decoder) use ($_getSupport) { return new PhpursArgonautDecoder(new PhpursArgonautKind(PhpursArgonautKind::BOOLEAN), $_getSupport($support), $decoder); };
$exports['typedMaybe'] = function ($support, $inner, $decoder) use ($_getSupport, $_kindOf) {
    $info = $_kindOf($inner);
    $kind = $info !== null ? new PhpursArgonautKind(PhpursArgonautKind::MAYBE, $info[0]) : new PhpursArgonautKind(PhpursArgonautKind::MAYBE, null, null, $inner);
    return new PhpursArgonautDecoder($kind, $_getSupport($support), $decoder);
};
$exports['typedArray'] = function ($support, $inner, $decoder) use ($_getSupport, $_kindOf) {
    $info = $_kindOf($inner);
    $kind = $info !== null ? new PhpursArgonautKind(PhpursArgonautKind::ARRAY, $info[0]) : new PhpursArgonautKind(PhpursArgonautKind::ARRAY, null, null, $inner);
    return new PhpursArgonautDecoder($kind, $_getSupport($support), $decoder);
};
$exports['typedRecord'] = function ($support, $row, $decoder) use ($_getSupport) {
    if (!($row instanceof PhpursArgonautRecordPlan)) {
        return $decoder;
    }
    return new PhpursArgonautDecoder(new PhpursArgonautKind(PhpursArgonautKind::RECORD, null, $row), $_getSupport($support), $decoder);
};
$exports['typedObject'] = function ($inner, $decoder, $right) use ($_kindOf) {
    $info = $_kindOf($inner);
    if ($info === null || $info[0]->tag !== PhpursArgonautKind::JSON) {
        return $decoder;
    }
    return new PhpursArgonautObjDecoder($decoder, $right);
};
$exports['typedFieldId'] = function ($inner, $impl) use ($_kindOf) {
    $info = $_kindOf($inner);
    return $info !== null ? new PhpursArgonautTagged($info[0], $info[1], $impl) : $impl;
};
$exports['typedFieldMaybe'] = function ($inner, $impl) use ($_kindOf) {
    $info = $_kindOf($inner);
    return $info !== null ? new PhpursArgonautTagged(new PhpursArgonautKind(PhpursArgonautKind::MAYBE, $info[0]), $info[1], $impl) : $impl;
};
$exports['fieldStep'] = function ($field, $step) use ($_kindOf) {
    $info = $_kindOf($field);
    return $info !== null ? new PhpursArgonautTagged($info[0], $info[1], $step) : $step;
};
$exports['decodeFieldFast'] = function ($decoder, $json) {
    if ($decoder instanceof PhpursArgonautDecoder) {
        return $decoder->decodeTop($json);
    }
    if ($decoder instanceof PhpursArgonautRecordPlan) {
        return $decoder->decodeDirect($json);
    }
    return $decoder($json);
};
$_mkGetField = static function ($optional, $nullable) use ($_getFieldDirect) {
    return static function ($fallback) use ($optional, $nullable, $_getFieldDirect) {
        return static function ($decoder, $obj = null, $key = null) use ($fallback, $optional, $nullable, $_getFieldDirect) {
            $n = \func_num_args();
            if ($n >= 3) {
                return $_getFieldDirect($fallback, $decoder, $obj, $key, $optional, $nullable);
            }
            if ($n === 2) {
                return static function ($key) use ($fallback, $decoder, $obj, $optional, $nullable, $_getFieldDirect) {
                    return $_getFieldDirect($fallback, $decoder, $obj, $key, $optional, $nullable);
                };
            }
            return static function ($obj, $key = null) use ($fallback, $decoder, $optional, $nullable, $_getFieldDirect) {
                if (\func_num_args() >= 2) {
                    return $_getFieldDirect($fallback, $decoder, $obj, $key, $optional, $nullable);
                }
                return static function ($key) use ($fallback, $decoder, $obj, $optional, $nullable, $_getFieldDirect) {
                    return $_getFieldDirect($fallback, $decoder, $obj, $key, $optional, $nullable);
                };
            };
        };
    };
};
$exports['getFieldImpl'] = function ($fallback) use ($_mkGetField) { return $_mkGetField(false, false)($fallback); };
$exports['getFieldOptionalImpl'] = function ($fallback) use ($_mkGetField) { return $_mkGetField(true, false)($fallback); };
$exports['getFieldOptionalNullableImpl'] = function ($fallback) use ($_mkGetField) { return $_mkGetField(true, true)($fallback); };
$exports['borrowObject'] = function ($decoder, $json) {
    if ($decoder instanceof PhpursArgonautObjDecoder && $json instanceof \stdClass) {
        return \class_exists(\Data\Either\Data_Either_Right::class, false)
            ? new \Data\Either\Data_Either_Right($json)
            : ($decoder->right)($json);
    }
    return $decoder($json);
};
$exports['schemaDecoderABI1'] = 1;
return $exports;
'''

DECODING_EXPECTED_SUCCESS = {
    'empty-arrays', 'flat-record-arrays', 'nested-records-and-variants',
    'null-and-missing-optionals', 'unicode-escaping-and-numbers',
    'optional-fields-missing', 'optional-fields-null',
}


def php_packages():
    pkgs = {}
    for directory in sorted((HTDOCS / 'phpurs').glob('phpurs-*')):
        cfg = directory / 'spago.yaml'
        if not cfg.is_file():
            continue
        for line in cfg.read_text().splitlines():
            s = line.strip()
            if s.startswith('name:'):
                name = s.split(':', 1)[1].strip().strip('"').strip("'")
                if name and name != 'starter':
                    pkgs[name] = directory
                break
    return pkgs


def prepare_codecs_copy(work):
    dest = work.parent / 'local-argonaut-codecs'
    if dest.exists():
        shutil.rmtree(dest)
    shutil.copytree(GOPURS_CODECS / 'src', dest / 'src')
    # Strip workspace section from spago.yaml so it works as a local extraPackage.
    raw = (GOPURS_CODECS / 'spago.yaml').read_text()
    pkg_only = raw.split('\nworkspace:', 1)[0] + '\n'
    (dest / 'spago.yaml').write_text(pkg_only)
    (dest / 'src/Data/Argonaut/Decode/Parser.php').write_text(CODECS_PARSER_PHP)
    (dest / 'src/Data/Argonaut/Decode/Internal/Record.php').write_text(CODECS_RECORD_PHP)
    return dest


def array_indexing_oracle(size, accesses, seed):
    source = [(i * 17 + seed * 31) % 251 + 1 for i in range(size)]
    start = seed % size
    return sum(source) * (accesses // size) + sum(source[(start + i) % size] for i in range(accesses % size))


def build_array_indexing_pure(work, env):
    if work.exists():
        shutil.rmtree(work)
    (work / 'src/Test/ArrayIndexing').mkdir(parents=True)
    shutil.copy2(ROOT / 'src/core/Test/ArrayIndexing/ArrayIndexing.purs',
                 work / 'src/Test/ArrayIndexing/ArrayIndexing.purs')
    (work / 'src/ArrayIndexingMain.purs').write_text('''module ArrayIndexingMain (main) where
import Prelude (pure)
import Effect (Effect)
import Test.ArrayIndexing (BoxedArray, nativeReads, boxedReads)
main :: Effect
  { nativeReads :: Array Int -> Int -> Int -> Int -> Int
  , boxedReads :: BoxedArray -> Int -> Int -> Int -> Int
  }
main = pure { nativeReads, boxedReads }
''')
    base = next(
        (
            ROOT / 'run/bak/php/modes' / name
            for name in ('pure-wip-included', 'stable', 'pure-stable')
            if (ROOT / 'run/bak/php/modes' / name / 'spago.lock').is_file()
            and (ROOT / 'run/bak/php/modes' / name / '.spago').exists()
        ),
        None,
    )
    if base is None:
        subprocess.run(
            [sys.executable, '-B', str(ROOT / 'bin/php/driver.py'), '--wip-included', '--build-only'],
            cwd=ROOT, env=env, check=True,
        )
        base = ROOT / 'run/bak/php/modes/pure-wip-included'
    shutil.copy2(base / 'spago.yaml', work / 'spago.yaml')
    shutil.copy2(base / 'spago.lock', work / 'spago.lock')
    (work / '.spago').symlink_to(base / '.spago')
    subprocess.run([str(PHPURS), '--spago', '--main', 'ArrayIndexingMain'], cwd=work, env=env, check=True)
    shutil.copy2(ROOT / 'bin/benchmark/array-indexing/driver.php', work / 'driver.php')
    (work / 'opcache').mkdir(exist_ok=True)


def run_array_indexing(work, modes, accesses, batches, env, processes=3, run_only=False):
    out = {}
    default_seeds = [5, 13, 29]
    seeds = (default_seeds + [47 + 2 * i for i in range(max(0, processes - len(default_seeds)))])[:processes]
    if 'pure' in modes:
        pure_dir = work / 'ArrayIndexing-pure'
        if run_only:
            if not (pure_dir / 'driver.php').is_file():
                raise FileNotFoundError(f'Missing frozen build: {pure_dir}')
            oc = pure_dir / 'opcache'
            if oc.exists():
                shutil.rmtree(oc)
            oc.mkdir(exist_ok=True)
        else:
            build_array_indexing_pure(pure_dir, env)
        proc_runs = []
        minima_boxed_16384 = []
        for seed in seeds:
            cmd = ['php', *PHP_FLAGS, '-d', f'opcache.file_cache={work / "ArrayIndexing-pure/opcache"}',
                   str(work / 'ArrayIndexing-pure/driver.php'), str(accesses), str(batches), str(seed)]
            raw = subprocess.check_output(cmd, cwd=work / 'ArrayIndexing-pure', env=env, text=True)
            rows = [json.loads(line) for line in raw.splitlines() if line.strip()]
            assert len(rows) == 6
            for row in rows:
                assert row['checksum'] == array_indexing_oracle(row['size'], accesses, seed)
                assert len(row['ns_per_access']) == batches
                if row['representation'] == 'boxed' and row['size'] == 16384:
                    minima_boxed_16384.append(min(row['ns_per_access']))
            proc_runs.append({'seed': seed, 'rows': rows})
        ns = statistics.median(minima_boxed_16384)
        out['php-pure'] = {
            'ns_per_access': ns,
            'boxed_16384_us': ns * accesses / 1000.0,
            'process_minima_ns': minima_boxed_16384,
            'process_runs': proc_runs,
        }
    for mode in ['ffi', 'fficc']:
        if mode not in modes:
            continue
        oc = work / f'ArrayIndexing-{mode}-opcache'
        oc.mkdir(parents=True, exist_ok=True)
        proc_runs = []
        minima_16384 = []
        for seed in seeds:
            cmd = ['php', *PHP_FLAGS, '-d', f'opcache.file_cache={oc}',
                   str(ROOT / 'bin/benchmark/array-indexing/driver_ffi.php'),
                   mode, str(accesses), str(batches), str(seed)]
            raw = subprocess.check_output(cmd, cwd=ROOT, env=env, text=True)
            rows = [json.loads(line) for line in raw.splitlines() if line.strip()]
            assert len(rows) == 3
            for row in rows:
                assert row['checksum'] == array_indexing_oracle(row['size'], accesses, seed)
                assert len(row['ns_per_access']) == batches
                if row['size'] == 16384:
                    minima_16384.append(min(row['ns_per_access']))
            proc_runs.append({'seed': seed, 'rows': rows})
        ns = statistics.median(minima_16384)
        out['php-' + mode] = {
            'ns_per_access': ns,
            'boxed_16384_us': ns * accesses / 1000.0,
            'process_minima_ns': minima_16384,
            'process_runs': proc_runs,
        }
    return out


def build_json_pure(work, suite, env):
    if work.exists():
        shutil.rmtree(work)
    (work / 'src/Test' / suite).mkdir(parents=True)
    shutil.copy2(ROOT / f'src/core/Test/{suite}/{suite}.purs', work / f'src/Test/{suite}/{suite}.purs')
    shutil.copy2(ROOT / f'src/core/Test/{suite}/{suite}.php', work / f'src/Test/{suite}/{suite}.php')
    entry = f'Test.{suite}'
    if suite == 'JsonTypedAst':
        # Ensure CoreFn.TypeTable is compiled alongside JsonTypedAst so Json.php can delegate to it.
        (work / 'src/JsonTypedAstEntry.purs').write_text('''module JsonTypedAstEntry (main) where
import Prelude
import Effect (Effect)
import PureScript.Backend.Optimizer.CoreFn.TypeTable (decodeTypeTablePS) as TT
import Test.JsonTypedAst (main) as Suite

keepTypeTable = TT.decodeTypeTablePS

main :: Effect Unit
main = Suite.main
''')
        entry = 'JsonTypedAstEntry'
    codecs = prepare_codecs_copy(work)
    deps = ['argonaut-core', 'argonaut-codecs', 'arrays', 'effect', 'either', 'integers',
            'maybe', 'ordered-collections', 'partial', 'prelude', 'strings', 'tuples']
    if suite == 'JsonTypedAst':
        deps.append('backend-optimizer')
    pkgs = php_packages()
    pkgs['argonaut-codecs'] = codecs
    if suite == 'JsonTypedAst':
        pkgs['backend-optimizer'] = PBO_PHPURS
    config = 'package:\n  name: php-json-diagnostic\n  dependencies:\n'
    for dep in sorted(deps):
        config += f'    - {dep}\n'
    config += 'workspace:\n  packageSet:\n    registry: 77.10.1\n  extraPackages:\n'
    for name, path in sorted(pkgs.items()):
        config += f'    {name}:\n      path: {json.dumps(str(path))}\n'
    (work / 'spago.yaml').write_text(config)
    spago_env = dict(env)
    spago_env['PATH'] = str(ROOT / 'run/bak/js/node_modules/.bin') + os.pathsep + spago_env['PATH']
    subprocess.run(['spago', 'fetch'], cwd=work, env=spago_env, check=True)
    subprocess.run([str(PHPURS), '--spago', '--main', entry], cwd=work, env=spago_env, check=True)
    (work / 'opcache').mkdir(exist_ok=True)
    return work / 'output' / entry / 'main.mod.php'


def validate_json_result(suite, mode, res, oracle):
    assert res['modules'] == oracle['modules'], f"{suite}/{mode}: modules mismatch"
    assert res['json_fingerprints'] == oracle['json_fingerprints'], f"{suite}/{mode}: json_fingerprints mismatch"
    if suite == 'JsonTypedAst':
        assert res['fingerprints'] == oracle['fingerprints'], f"{suite}/{mode}: fingerprints mismatch"
    else:
        assert res['names'] == oracle['names'] and res['timed_cases'] == oracle['timed_cases']
        if mode == 'pure':
            assert res['fingerprints'] == oracle['fingerprints'], f"{suite}/pure: fingerprints mismatch"
        else:
            for name, got, want in zip(res['names'], res['fingerprints'], oracle['fingerprints']):
                if name in DECODING_EXPECTED_SUCCESS:
                    assert got == want, f"{suite}/{mode}: {name} mismatch"
                else:
                    assert got == '', f"{suite}/{mode}: {name} accepted malformed input"


def run_json_suite(work, suite, modes, processes, env, run_only=False):
    if suite == 'JsonDecoding':
        corpus_path = ROOT / 'test/fixtures/json-decoding/corpus.json'
        oracle = json.loads((ROOT / 'test/fixtures/json-decoding/expected.json').read_text())
        ffi_script = ROOT / 'bin/benchmark/json-diagnostic/php_dec.php'
    else:
        work.mkdir(parents=True, exist_ok=True)
        corpus_path = work / 'tast-corpus.json'
        if not (run_only and corpus_path.is_file()):
            corpus_path.write_bytes(gzip.decompress((ROOT / 'test/fixtures/json-typed-ast/tast-corpus.json.gz').read_bytes()))
        oracle = json.loads((ROOT / 'test/fixtures/json-typed-ast/expected.json').read_text())
        ffi_script = ROOT / 'bin/benchmark/json-diagnostic/php_tast.php'

    run_env = dict(env, DIAG_CORPUS=str(corpus_path))
    out = {}
    if 'pure' in modes:
        entry_name = 'JsonTypedAstEntry' if suite == 'JsonTypedAst' else f'Test.{suite}'
        pure_dir = work / f'{suite}-pure'
        oc = pure_dir / 'opcache'
        if run_only:
            entry_php = pure_dir / 'output' / entry_name / 'main.mod.php'
            if not entry_php.is_file():
                raise FileNotFoundError(f'Missing frozen build: {entry_php}')
            if oc.exists():
                shutil.rmtree(oc)
            oc.mkdir(exist_ok=True)
        else:
            entry_php = build_json_pure(pure_dir, suite, env)
        runs = []
        for p in range(processes):
            raw = subprocess.check_output(
                ['php', *PHP_FLAGS, '-d', f'opcache.file_cache={oc}', str(entry_php)],
                cwd=work / f'{suite}-pure', env=run_env, text=True)
            res = json.loads(raw)
            validate_json_result(suite, 'pure', res, oracle)
            runs.append(res)
            print(f"{suite} php-pure proc {p+1}/{processes}: combined={res['phases']['combined']['time_us']:.2f} us", flush=True)
        out['php-pure'] = {
            phase: statistics.median(r['phases'][phase]['time_us'] for r in runs)
            for phase in ['parse', 'decode', 'combined']
        }
        out['php-pure']['process_runs'] = runs
    for mode in ['ffi', 'fficc']:
        if mode not in modes:
            continue
        oc = work / f'{suite}-{mode}-opcache'
        oc.mkdir(parents=True, exist_ok=True)
        runs = []
        for p in range(processes):
            raw = subprocess.check_output(
                ['php', *PHP_FLAGS, '-d', f'opcache.file_cache={oc}', str(ffi_script), mode],
                cwd=ROOT, env=run_env, text=True)
            res = json.loads(raw)
            validate_json_result(suite, mode, res, oracle)
            runs.append(res)
            print(f"{suite} php-{mode} proc {p+1}/{processes}: combined={res['phases']['combined']['time_us']:.2f} us", flush=True)
        out['php-' + mode] = {
            phase: statistics.median(r['phases'][phase]['time_us'] for r in runs)
            for phase in ['parse', 'decode', 'combined']
        }
        out['php-' + mode]['process_runs'] = runs
    return out


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--suite', choices=['ArrayIndexing', 'JsonDecoding', 'JsonTypedAst', 'all'], default='all')
    parser.add_argument('--mode', choices=['pure', 'ffi', 'fficc', 'all'], default='all')
    parser.add_argument('--processes', type=int, default=3)
    parser.add_argument('--accesses', type=int, default=1 << 23)
    parser.add_argument('--batches', type=int, default=10)
    parser.add_argument('--work-dir', type=Path, default=ROOT / 'run/bak/php/modes/diagnostics')
    parser.add_argument('--run-only', action='store_true')
    parser.add_argument('--output', type=Path)
    args = parser.parse_args()

    suites = ['ArrayIndexing', 'JsonDecoding', 'JsonTypedAst'] if args.suite == 'all' else [args.suite]
    modes = ['pure', 'ffi', 'fficc'] if args.mode == 'all' else [args.mode]
    work = args.work_dir.resolve()
    work.mkdir(parents=True, exist_ok=True)
    env = os.environ.copy()

    results = {}
    for suite in suites:
        print(f'=== PHP diagnostic: {suite} ({",".join(modes)}) ===', flush=True)
        if suite == 'ArrayIndexing':
            results[suite] = run_array_indexing(
                work, modes, args.accesses, args.batches, env, processes=args.processes, run_only=args.run_only,
            )
        else:
            results[suite] = run_json_suite(work, suite, modes, args.processes, env, run_only=args.run_only)

    if args.output:
        args.output.parent.mkdir(parents=True, exist_ok=True)
        args.output.write_text(json.dumps(results, indent=2) + '\n')
        print(f'Wrote {args.output}', flush=True)
    else:
        summary = {}
        for suite, data in results.items():
            summary[suite] = {
                k: (v['boxed_16384_us'] if suite == 'ArrayIndexing' else v['combined'])
                for k, v in data.items()
            }
        print(json.dumps(summary, indent=2))


if __name__ == '__main__':
    main()
