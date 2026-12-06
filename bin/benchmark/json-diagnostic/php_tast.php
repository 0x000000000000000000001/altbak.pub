<?php
// FP-style and imperative PHP FFI benchmarks for JSON to Typed AST diagnostic.
// Mirrors var/benchmark/json-tast-js-psgo-20261128/js_tast.mjs 1-to-1.

$mode = $argv[1] ?? 'ffi';
if (!in_array($mode, ['ffi', 'fficc'], true)) {
    fwrite(STDERR, "Usage: php php_tast.php <ffi|fficc>\n");
    exit(1);
}

function canonical($value) {
    if (is_array($value)) {
        $out = [];
        foreach ($value as $item) {
            $out[] = canonical($item);
        }
        return $out;
    }
    if ($value instanceof \stdClass) {
        $arr = (array) $value;
        ksort($arr, SORT_STRING);
        $obj = new \stdClass();
        foreach ($arr as $k => $v) {
            $obj->$k = canonical($v);
        }
        return $obj;
    }
    return $value;
}

function hashVal($value): string {
    $json = json_encode(canonical($value), JSON_UNESCAPED_UNICODE | JSON_UNESCAPED_SLASHES);
    $json = str_replace(
        ['<', '>', '&', "\xe2\x80\xa8", "\xe2\x80\xa9"],
        ['\\u003c', '\\u003e', '\\u0026', '\\u2028', '\\u2029'],
        $json
    );
    return hash('sha256', $json);
}

function decodeStrLit($v): string {
    if (is_string($v)) return $v;
    if (is_array($v)) {
        $out = '';
        foreach ($v as $cp) {
            $cp = (int) $cp;
            if ($cp < 0x80) $out .= chr($cp);
            elseif ($cp < 0x800) $out .= chr(0xc0 | ($cp >> 6)) . chr(0x80 | ($cp & 0x3f));
            elseif ($cp < 0x10000) $out .= chr(0xe0 | ($cp >> 12)) . chr(0x80 | (($cp >> 6) & 0x3f)) . chr(0x80 | ($cp & 0x3f));
            else $out .= chr(0xf0 | ($cp >> 18)) . chr(0x80 | (($cp >> 12) & 0x3f)) . chr(0x80 | (($cp >> 6) & 0x3f)) . chr(0x80 | ($cp & 0x3f));
        }
        return $out;
    }
    throw new \RuntimeException('StringLiteral');
}

function decodeStrTT($v): string {
    if (is_string($v)) return $v;
    if (is_array($v)) {
        $out = '';
        foreach ($v as $u) {
            $u = (int) $u;
            if ($u < 0x80) $out .= chr($u);
            elseif ($u < 0x800) $out .= chr(0xc0 | ($u >> 6)) . chr(0x80 | ($u & 0x3f));
            else $out .= chr(0xe0 | ($u >> 12)) . chr(0x80 | (($u >> 6) & 0x3f)) . chr(0x80 | ($u & 0x3f));
        }
        return $out;
    }
    throw new \RuntimeException('StrTT');
}

function decodeInt($v): int {
    if (!is_int($v) && !(is_float($v) && is_finite($v) && floor($v) === $v)) {
        throw new \RuntimeException('Int');
    }
    if ($v == 2147483648) return -2147483648;
    if ($v < -2147483648 || $v > 2147483647) {
        throw new \RuntimeException('Int');
    }
    return (int) $v;
}

function parseTypeRef($j): array {
    if (is_string($j)) return ['k' => 'Static', 'v' => ['k' => $j]];
    if ($j instanceof \stdClass) {
        if (!property_exists($j, 'type') && property_exists($j, 'TypeVar')) {
            return ['k' => 'Static', 'v' => ['k' => 'TypeVar', 'v' => decodeStrTT($j->TypeVar)]];
        }
        switch ($j->type ?? null) {
            case 'Int': case 'Number': case 'String': case 'Char': case 'Boolean': case 'Unit': case 'Any':
                return ['k' => 'Static', 'v' => ['k' => $j->type]];
            case 'TypeVar':
                return ['k' => 'Static', 'v' => ['k' => 'TypeVar', 'v' => decodeStrTT($j->name)]];
            case 'TypeLevelString':
                return ['k' => 'Static', 'v' => ['k' => 'TypeLevelString', 'v' => decodeStrTT($j->value)]];
            case 'Adt':
                return ['k' => 'Adt', 'name' => implode('.', $j->fqn), 'fqn' => $j->fqn, 'args' => $j->args];
            case 'TypeApp':
                return ['k' => 'TypeApp', 'ctor' => $j->constructor, 'args' => $j->args];
            case 'Func':
                return ['k' => 'Func', 'args' => $j->args, 'ret' => $j->ret];
            case 'Array':
                return ['k' => 'Array', 'el' => $j->element];
            case 'Record':
                return ['k' => 'Record', 'row' => $j->row];
            case 'Row':
                $fields = [];
                foreach ($j->fields as $f) {
                    $fields[] = ['label' => decodeStrTT($f->label), 'typeId' => $f->type];
                }
                return ['k' => 'Row', 'fields' => $fields, 'tail' => $j->tail ?? null];
            case 'ForAll':
                return ['k' => 'ForAll', 'vars' => $j->vars, 'body' => $j->body];
            case 'ConstrainedType':
                $cs = [];
                foreach ($j->constraints as $c) {
                    $cs[] = ['fqn' => $c->fqn, 'args' => $c->args];
                }
                return ['k' => 'Constrained', 'cs' => $cs, 'body' => $j->body];
        }
    }
    throw new \RuntimeException('Bad typeRef');
}

function resolveTypeTable(array $raw, bool $fpStyle): array {
    $n = count($raw);
    if ($fpStyle) {
        $refs = array_map('parseTypeRef', $raw);
    } else {
        $refs = [];
        for ($i = 0; $i < $n; $i++) {
            $refs[$i] = parseTypeRef($raw[$i]);
        }
    }
    $res = array_fill(0, $n, null);
    $pending = $n > 0 ? range(0, $n - 1) : [];

    $getId = static function (bool $force, int $id) use (&$res, $n): ?array {
        $v = ($id >= 0 && $id < $n) ? $res[$id] : null;
        if ($v !== null) return $v;
        return $force ? ['k' => 'Any'] : null;
    };
    $getArgs = static function (bool $force, array $ids) use ($getId): ?array {
        $out = [];
        foreach ($ids as $id) {
            $v = $getId($force, $id);
            if ($v === null) return null;
            $out[] = $v;
        }
        return $out;
    };
    $resolveOne = static function (bool $force, array $r) use ($getId, $getArgs): ?array {
        switch ($r['k']) {
            case 'Static': return $r['v'];
            case 'Adt':
                $a = $getArgs($force, $r['args']);
                return $a !== null ? ['k' => 'ADT', 'name' => $r['name'], 'fqn' => $r['fqn'], 'args' => $a] : null;
            case 'TypeApp':
                $c = $getId($force, $r['ctor']);
                if ($c === null) return null;
                $a = $getArgs($force, $r['args']);
                return $a !== null ? ['k' => 'TypeApp', 'base' => $c, 'args' => $a] : null;
            case 'Func':
                $a = $getArgs($force, $r['args']);
                $ret = $getId($force, $r['ret']);
                return ($a !== null && $ret !== null) ? ['k' => 'Func', 'args' => $a, 'ret' => $ret] : null;
            case 'Array':
                $e = $getId($force, $r['el']);
                return $e !== null ? ['k' => 'Array', 'el' => $e] : null;
            case 'Record':
                $row = $getId($force, $r['row']);
                return $row !== null ? ['k' => 'Record', 'row' => $row] : null;
            case 'Row':
                $fs = [];
                foreach ($r['fields'] as $f) {
                    $t = $getId($force, $f['typeId']);
                    if ($t === null) return null;
                    $fs[] = [$f['label'], $t];
                }
                if ($r['tail'] === null) return ['k' => 'Row', 'fields' => $fs, 'tail' => null];
                $tl = $getId($force, $r['tail']);
                return $tl !== null ? ['k' => 'Row', 'fields' => $fs, 'tail' => $tl] : null;
            case 'ForAll':
                $b = $getId($force, $r['body']);
                return $b !== null ? ['k' => 'ForAll', 'vars' => $r['vars'], 'body' => $b] : null;
            case 'Constrained':
                $cs = [];
                foreach ($r['cs'] as $c) {
                    $a = $getArgs($force, $c['args']);
                    if ($a === null) return null;
                    $cs[] = [$c['fqn'], $a];
                }
                $b = $getId($force, $r['body']);
                return $b !== null ? ['k' => 'ConstrainedType', 'cs' => $cs, 'body' => $b] : null;
        }
        return null;
    };

    $settle = static function () use (&$pending, &$res, $refs, $resolveOne): void {
        while (true) {
            $next = [];
            foreach ($pending as $ix) {
                $v = $resolveOne(false, $refs[$ix]);
                if ($v !== null) {
                    $res[$ix] = $v;
                } else {
                    $next[] = $ix;
                }
            }
            if (count($next) === count($pending)) break;
            $pending = $next;
        }
    };
    $settle();
    while (count($pending) > 0) {
        $ix = array_shift($pending);
        $res[$ix] = $resolveOne(true, $refs[$ix]);
        $settle();
    }
    return $res;
}

const EMPTY_SPAN = ['path' => '<internal>', 'start' => ['line' => 0, 'column' => 0], 'end' => ['line' => 0, 'column' => 0]];

function decodeUsage(string $modName, \stdClass $obj): ?array {
    $bu = null;
    if (isset($obj->bindingUsage)) {
        $u = $obj->bindingUsage;
        $bid = decodeInt($u->bindingId);
        $mu = null;
        if (isset($u->maxUses)) {
            $mv = $u->maxUses;
            if ((!is_int($mv) && !(is_float($mv) && is_finite($mv) && floor($mv) === $mv)) || $mv < 0) {
                throw new \RuntimeException('maxUses');
            }
            $mu = $mv <= 2147483647 ? (int) $mv : null;
        }
        $bu = ['binding' => ['modName' => $modName, 'id' => $bid], 'maxUses' => $mu, 'esc' => $u->hasEscapingUseContext ?? null];
    }
    $vu = null;
    if (isset($obj->variableUse)) {
        $u = $obj->variableUse;
        $bid = decodeInt($u->bindingId);
        $llu = $u->lastLocalUse ?? null;
        if ($llu !== null && $llu !== true) {
            throw new \RuntimeException('lastLocalUse');
        }
        $vu = ['binding' => ['modName' => $modName, 'id' => $bid], 'lastLocalUse' => $llu];
    }
    return ($bu === null && $vu === null) ? null : ['bu' => $bu, 'vu' => $vu];
}

function decodeMeta($m): ?array {
    if ($m === null) return null;
    if ($m->metaType === 'IsConstructor') {
        return ['k' => 'IsConstructor', 'ct' => $m->constructorType, 'ids' => $m->identifiers];
    }
    return ['k' => $m->metaType];
}

function decodeAnn(string $modName, array $tt, \stdClass $obj, bool $withUsage): array {
    $meta = decodeMeta($obj->meta ?? null);
    $type = (isset($obj->type) && $obj->type >= 0 && $obj->type < count($tt)) ? $tt[$obj->type] : null;
    $usage = $withUsage ? decodeUsage($modName, $obj) : null;
    return ['span' => EMPTY_SPAN, 'meta' => $meta, 'type' => $type, 'usage' => $usage];
}

// --- FP-style PHP decoder (array_map, pure recursive closures, immutable arrays) ---
function decodeModuleFP(\stdClass $obj): array {
    $tt = isset($obj->typeTable) ? resolveTypeTable($obj->typeTable, true) : [];
    $name = implode('.', $obj->moduleName);
    $path = $obj->modulePath;
    $span = [
        'path' => $path,
        'start' => ['line' => $obj->sourceSpan->start[0], 'column' => $obj->sourceSpan->start[1]],
        'end' => ['line' => $obj->sourceSpan->end[0], 'column' => $obj->sourceSpan->end[1]],
    ];
    $decAnn = static fn(\stdClass $a): array => decodeAnn($name, $tt, $a, true);
    $decQual = static fn(\stdClass $q): array => [
        'mod' => isset($q->moduleName) ? implode('.', $q->moduleName) : null,
        'id' => $q->identifier,
    ];
    $decLit = static function (callable $dec, \stdClass $l): array {
        switch ($l->literalType) {
            case 'IntLiteral': return ['k' => 'LitInt', 'v' => decodeInt($l->value)];
            case 'NumberLiteral': return ['k' => 'LitNumber', 'v' => $l->value];
            case 'StringLiteral': return ['k' => 'LitString', 'v' => decodeStrLit($l->value)];
            case 'CharLiteral': return ['k' => 'LitChar', 'v' => $l->value];
            case 'BooleanLiteral': return ['k' => 'LitBoolean', 'v' => $l->value];
            case 'ArrayLiteral': return ['k' => 'LitArray', 'v' => array_map($dec, $l->value)];
            case 'ObjectLiteral':
                return ['k' => 'LitRecord', 'v' => array_map(static fn($kv) => [decodeStrLit($kv[0]), $dec($kv[1])], $l->value)];
        }
        throw new \RuntimeException('Bad literal');
    };
    $decBinder = null;
    $decBinder = static function (\stdClass $b) use (&$decBinder, $decAnn, $decQual, $decLit): array {
        $ann = $decAnn($b->annotation);
        switch ($b->binderType) {
            case 'NullBinder': return ['k' => 'BinderNull', 'ann' => $ann];
            case 'VarBinder': return ['k' => 'BinderVar', 'ann' => $ann, 'id' => $b->identifier];
            case 'LiteralBinder': return ['k' => 'BinderLit', 'ann' => $ann, 'lit' => $decLit($decBinder, $b->literal)];
            case 'ConstructorBinder':
                return [
                    'k' => 'BinderConstructor',
                    'ann' => $ann,
                    'ty' => $decQual($b->typeName),
                    'ct' => $decQual($b->name ?? $b->constructorName),
                    'bs' => array_map($decBinder, $b->binders),
                ];
            case 'NamedBinder':
                return ['k' => 'BinderNamed', 'ann' => $ann, 'id' => $b->identifier, 'b' => $decBinder($b->binder)];
        }
        throw new \RuntimeException('Bad binder');
    };
    $decBind = null;
    $decExpr = null;
    $decExpr = static function (\stdClass $e) use (&$decExpr, &$decBind, $decAnn, $decQual, $decLit, $decBinder, $tt): array {
        $ann = $decAnn($e->annotation);
        switch ($e->type) {
            case 'Var': return ['k' => 'ExprVar', 'ann' => $ann, 'v' => $decQual($e->value)];
            case 'Literal': return ['k' => 'ExprLit', 'ann' => $ann, 'lit' => $decLit($decExpr, $e->value)];
            case 'Constructor':
                return [
                    'k' => 'ExprConstructor',
                    'ann' => $ann,
                    'ty' => $e->typeName,
                    'ct' => $e->name ?? $e->constructorName,
                    'fs' => array_map('decodeStrLit', $e->fields ?? $e->fieldNames),
                ];
            case 'Accessor': return ['k' => 'ExprAccessor', 'ann' => $ann, 'e' => $decExpr($e->expression), 'f' => decodeStrLit($e->fieldName)];
            case 'ObjectUpdate':
                return [
                    'k' => 'ExprUpdate',
                    'ann' => $ann,
                    'e' => $decExpr($e->expression),
                    'us' => array_map(static fn($kv) => [decodeStrLit($kv[0]), $decExpr($kv[1])], $e->updates),
                ];
            case 'Abs': return ['k' => 'ExprAbs', 'ann' => $ann, 'arg' => $e->argument, 'body' => $decExpr($e->body)];
            case 'App': return ['k' => 'ExprApp', 'ann' => $ann, 'fn' => $decExpr($e->abstraction), 'arg' => $decExpr($e->argument)];
            case 'TypeApp': return ['k' => 'ExprTypeApp', 'ann' => $ann, 'e' => $decExpr($e->expression), 't' => $tt[$e->typeArgument]];
            case 'Case':
                return [
                    'k' => 'ExprCase',
                    'ann' => $ann,
                    'es' => array_map($decExpr, $e->caseExpressions),
                    'alts' => array_map(static fn($a) => [
                        'bs' => array_map($decBinder, $a->binders),
                        'g' => !empty($a->isGuarded)
                            ? ['k' => 'Guarded', 'gs' => array_map(static fn($g) => ['c' => $decExpr($g->guard), 'e' => $decExpr($g->expression)], $a->expressions)]
                            : ['k' => 'Unconditional', 'e' => $decExpr($a->expression)],
                    ], $e->caseAlternatives),
                ];
            case 'Let':
                return ['k' => 'ExprLet', 'ann' => $ann, 'bs' => array_map($decBind, $e->binds), 'e' => $decExpr($e->expression)];
        }
        throw new \RuntimeException('Bad expr');
    };
    $decBinding = static fn(\stdClass $b): array => ['ann' => $decAnn($b->annotation), 'id' => $b->identifier, 'e' => $decExpr($b->expression)];
    $decBind = static fn(\stdClass $b): array => $b->bindType === 'NonRec'
        ? ['k' => 'NonRec', 'b' => $decBinding($b)]
        : ['k' => 'Rec', 'bs' => array_map($decBinding, $b->binds)];

    $imports = array_map(static fn($im) => ['ann' => $decAnn($im->annotation), 'mod' => implode('.', $im->moduleName)], $obj->imports);
    $reExports = [];
    foreach ((array) $obj->reExports as $mn => $ids) {
        foreach ($ids as $id) {
            $reExports[] = ['mod' => (string) $mn, 'id' => $id];
        }
    }
    $dataDecls = array_map(static fn($d) => [
        'name' => $d->name ?? $d->typeName,
        'vars' => $d->vars ?? $d->typeVars ?? [],
        'ctors' => array_map(static fn($c) => [
            'name' => $c->name ?? $c->constructorName,
            'fields' => array_map(static fn($i) => $tt[$i], $c->fields ?? $c->fieldTypes),
        ], $d->constructors),
    ], $obj->dataDecls ?? []);
    $classDecls = array_map(static fn($c) => [
        'name' => $c->name,
        'vars' => $c->vars ?? [],
        'scs' => array_map(static fn($s) => [$s->fqn, array_map(static fn($i) => $tt[$i], $s->args)], $c->superclasses),
        'ms' => array_map(static fn($m) => [$m->name, $tt[$m->type]], $c->methods),
    ], $obj->classDecls ?? []);
    $decls = array_map($decBind, $obj->decls);
    $fAnns = isset($obj->foreignAnnotations) ? (array) $obj->foreignAnnotations : [];
    $foreign = array_map(static fn($id) => [
        $id,
        array_key_exists($id, $fAnns) ? decodeAnn($name, $tt, $fAnns[$id], false)['type'] : null,
    ], $obj->foreign);
    usort($foreign, static fn($a, $b) => strcmp($a[0], $b[0]));
    $comments = array_map(static fn($c) => property_exists($c, 'LineComment')
        ? ['k' => 'LineComment', 'v' => $c->LineComment]
        : ['k' => 'BlockComment', 'v' => $c->BlockComment], $obj->comments);

    return [
        'name' => $name, 'path' => $path, 'span' => $span, 'imports' => $imports,
        'exports' => $obj->exports, 'reExports' => $reExports, 'dataDecls' => $dataDecls,
        'classDecls' => $classDecls, 'decls' => $decls, 'foreign' => $foreign, 'comments' => $comments,
    ];
}

// --- Imperative PHP decoder (direct foreach/for loops, named functions) ---
function impDecQual(\stdClass $q): array {
    return ['mod' => isset($q->moduleName) ? implode('.', $q->moduleName) : null, 'id' => $q->identifier];
}

function impDecLit(string $modName, array $tt, bool $isExpr, \stdClass $l): array {
    switch ($l->literalType) {
        case 'IntLiteral': return ['k' => 'LitInt', 'v' => decodeInt($l->value)];
        case 'NumberLiteral': return ['k' => 'LitNumber', 'v' => $l->value];
        case 'StringLiteral': return ['k' => 'LitString', 'v' => decodeStrLit($l->value)];
        case 'CharLiteral': return ['k' => 'LitChar', 'v' => $l->value];
        case 'BooleanLiteral': return ['k' => 'LitBoolean', 'v' => $l->value];
        case 'ArrayLiteral':
            $out = [];
            foreach ($l->value as $item) {
                $out[] = $isExpr ? impDecExpr($modName, $tt, $item) : impDecBinder($modName, $tt, $item);
            }
            return ['k' => 'LitArray', 'v' => $out];
        case 'ObjectLiteral':
            $out = [];
            foreach ($l->value as $kv) {
                $out[] = [decodeStrLit($kv[0]), $isExpr ? impDecExpr($modName, $tt, $kv[1]) : impDecBinder($modName, $tt, $kv[1])];
            }
            return ['k' => 'LitRecord', 'v' => $out];
    }
    throw new \RuntimeException('Bad literal');
}

function impDecBinder(string $modName, array $tt, \stdClass $b): array {
    $ann = decodeAnn($modName, $tt, $b->annotation, true);
    switch ($b->binderType) {
        case 'NullBinder': return ['k' => 'BinderNull', 'ann' => $ann];
        case 'VarBinder': return ['k' => 'BinderVar', 'ann' => $ann, 'id' => $b->identifier];
        case 'LiteralBinder': return ['k' => 'BinderLit', 'ann' => $ann, 'lit' => impDecLit($modName, $tt, false, $b->literal)];
        case 'ConstructorBinder':
            $bs = [];
            foreach ($b->binders as $child) {
                $bs[] = impDecBinder($modName, $tt, $child);
            }
            return ['k' => 'BinderConstructor', 'ann' => $ann, 'ty' => impDecQual($b->typeName), 'ct' => impDecQual($b->name ?? $b->constructorName), 'bs' => $bs];
        case 'NamedBinder':
            return ['k' => 'BinderNamed', 'ann' => $ann, 'id' => $b->identifier, 'b' => impDecBinder($modName, $tt, $b->binder)];
    }
    throw new \RuntimeException('Bad binder');
}

function impDecExpr(string $modName, array $tt, \stdClass $e): array {
    $ann = decodeAnn($modName, $tt, $e->annotation, true);
    switch ($e->type) {
        case 'Var': return ['k' => 'ExprVar', 'ann' => $ann, 'v' => impDecQual($e->value)];
        case 'Literal': return ['k' => 'ExprLit', 'ann' => $ann, 'lit' => impDecLit($modName, $tt, true, $e->value)];
        case 'Constructor':
            $fs = [];
            foreach ($e->fields ?? $e->fieldNames as $f) {
                $fs[] = decodeStrLit($f);
            }
            return ['k' => 'ExprConstructor', 'ann' => $ann, 'ty' => $e->typeName, 'ct' => $e->name ?? $e->constructorName, 'fs' => $fs];
        case 'Accessor': return ['k' => 'ExprAccessor', 'ann' => $ann, 'e' => impDecExpr($modName, $tt, $e->expression), 'f' => decodeStrLit($e->fieldName)];
        case 'ObjectUpdate':
            $us = [];
            foreach ($e->updates as $kv) {
                $us[] = [decodeStrLit($kv[0]), impDecExpr($modName, $tt, $kv[1])];
            }
            return ['k' => 'ExprUpdate', 'ann' => $ann, 'e' => impDecExpr($modName, $tt, $e->expression), 'us' => $us];
        case 'Abs': return ['k' => 'ExprAbs', 'ann' => $ann, 'arg' => $e->argument, 'body' => impDecExpr($modName, $tt, $e->body)];
        case 'App': return ['k' => 'ExprApp', 'ann' => $ann, 'fn' => impDecExpr($modName, $tt, $e->abstraction), 'arg' => impDecExpr($modName, $tt, $e->argument)];
        case 'TypeApp': return ['k' => 'ExprTypeApp', 'ann' => $ann, 'e' => impDecExpr($modName, $tt, $e->expression), 't' => $tt[$e->typeArgument]];
        case 'Case':
            $es = [];
            foreach ($e->caseExpressions as $ce) {
                $es[] = impDecExpr($modName, $tt, $ce);
            }
            $alts = [];
            foreach ($e->caseAlternatives as $a) {
                $bs = [];
                foreach ($a->binders as $bd) {
                    $bs[] = impDecBinder($modName, $tt, $bd);
                }
                if (!empty($a->isGuarded)) {
                    $gs = [];
                    foreach ($a->expressions as $ge) {
                        $gs[] = ['c' => impDecExpr($modName, $tt, $ge->guard), 'e' => impDecExpr($modName, $tt, $ge->expression)];
                    }
                    $g = ['k' => 'Guarded', 'gs' => $gs];
                } else {
                    $g = ['k' => 'Unconditional', 'e' => impDecExpr($modName, $tt, $a->expression)];
                }
                $alts[] = ['bs' => $bs, 'g' => $g];
            }
            return ['k' => 'ExprCase', 'ann' => $ann, 'es' => $es, 'alts' => $alts];
        case 'Let':
            $bs = [];
            foreach ($e->binds as $b) {
                $bs[] = impDecBind($modName, $tt, $b);
            }
            return ['k' => 'ExprLet', 'ann' => $ann, 'bs' => $bs, 'e' => impDecExpr($modName, $tt, $e->expression)];
    }
    throw new \RuntimeException('Bad expr');
}

function impDecBind(string $modName, array $tt, \stdClass $b): array {
    if ($b->bindType === 'NonRec') {
        return ['k' => 'NonRec', 'b' => ['ann' => decodeAnn($modName, $tt, $b->annotation, true), 'id' => $b->identifier, 'e' => impDecExpr($modName, $tt, $b->expression)]];
    }
    $bs = [];
    foreach ($b->binds as $item) {
        $bs[] = ['ann' => decodeAnn($modName, $tt, $item->annotation, true), 'id' => $item->identifier, 'e' => impDecExpr($modName, $tt, $item->expression)];
    }
    return ['k' => 'Rec', 'bs' => $bs];
}

function decodeModuleImp(\stdClass $obj): array {
    $tt = isset($obj->typeTable) ? resolveTypeTable($obj->typeTable, false) : [];
    $name = implode('.', $obj->moduleName);
    $path = $obj->modulePath;
    $sp = $obj->sourceSpan;
    $span = ['path' => $path, 'start' => ['line' => $sp->start[0], 'column' => $sp->start[1]], 'end' => ['line' => $sp->end[0], 'column' => $sp->end[1]]];
    $imports = [];
    foreach ($obj->imports as $im) {
        $imports[] = ['ann' => decodeAnn($name, $tt, $im->annotation, true), 'mod' => implode('.', $im->moduleName)];
    }
    $reExports = [];
    foreach ((array) $obj->reExports as $mn => $arr) {
        foreach ($arr as $id) {
            $reExports[] = ['mod' => (string) $mn, 'id' => $id];
        }
    }
    $dataDecls = [];
    foreach ($obj->dataDecls ?? [] as $d) {
        $cs = [];
        foreach ($d->constructors as $c) {
            $fs = [];
            foreach ($c->fields ?? $c->fieldTypes as $fid) {
                $fs[] = $tt[$fid];
            }
            $cs[] = ['name' => $c->name ?? $c->constructorName, 'fields' => $fs];
        }
        $dataDecls[] = ['name' => $d->name ?? $d->typeName, 'vars' => $d->vars ?? $d->typeVars ?? [], 'ctors' => $cs];
    }
    $classDecls = [];
    foreach ($obj->classDecls ?? [] as $c) {
        $scs = [];
        foreach ($c->superclasses as $s) {
            $args = [];
            foreach ($s->args as $aid) {
                $args[] = $tt[$aid];
            }
            $scs[] = [$s->fqn, $args];
        }
        $ms = [];
        foreach ($c->methods as $m) {
            $ms[] = [$m->name, $tt[$m->type]];
        }
        $classDecls[] = ['name' => $c->name, 'vars' => $c->vars ?? [], 'scs' => $scs, 'ms' => $ms];
    }
    $decls = [];
    foreach ($obj->decls as $b) {
        $decls[] = impDecBind($name, $tt, $b);
    }
    $fAnns = isset($obj->foreignAnnotations) ? (array) $obj->foreignAnnotations : [];
    $foreign = [];
    foreach ($obj->foreign as $id) {
        $foreign[] = [$id, array_key_exists($id, $fAnns) ? decodeAnn($name, $tt, $fAnns[$id], false)['type'] : null];
    }
    usort($foreign, static fn($a, $b) => strcmp($a[0], $b[0]));
    $comments = [];
    foreach ($obj->comments as $c) {
        $comments[] = property_exists($c, 'LineComment')
            ? ['k' => 'LineComment', 'v' => $c->LineComment]
            : ['k' => 'BlockComment', 'v' => $c->BlockComment];
    }
    return [
        'name' => $name, 'path' => $path, 'span' => $span, 'imports' => $imports,
        'exports' => $obj->exports, 'reExports' => $reExports, 'dataDecls' => $dataDecls,
        'classDecls' => $classDecls, 'decls' => $decls, 'foreign' => $foreign, 'comments' => $comments,
    ];
}

// Canonical fingerprinter matching Test.JsonTypedAst.purs 1-to-1
function fOpt(callable $f, $v): array {
    return $v === null ? ['Nothing'] : ['Just', $f($v)];
}
function fSpan(array $s): array {
    return ['SourceSpan', $s['path'], ['SourcePos', $s['start']['line'], $s['start']['column']], ['SourcePos', $s['end']['line'], $s['end']['column']]];
}
function fType(array $t): array {
    switch ($t['k']) {
        case 'Int': case 'Number': case 'String': case 'Char': case 'Boolean': case 'Unit': case 'Any': return [$t['k']];
        case 'TypeLevelString': case 'TypeVar': return [$t['k'], $t['v']];
        case 'Array': return ['Array', fType($t['el'])];
        case 'ADT': return ['ADT', $t['name'], $t['fqn'], array_map('fType', $t['args'])];
        case 'TypeApp': return ['TypeApp', fType($t['base']), array_map('fType', $t['args'])];
        case 'Func': return ['Func', array_map('fType', $t['args']), fType($t['ret'])];
        case 'Row': return ['Row', array_map(static fn($kv) => [$kv[0], fType($kv[1])], $t['fields']), fOpt('fType', $t['tail'])];
        case 'Record': return ['Record', fType($t['row'])];
        case 'ForAll': return ['ForAll', $t['vars'], fType($t['body'])];
        case 'ConstrainedType': return ['ConstrainedType', array_map(static fn($ca) => [$ca[0], array_map('fType', $ca[1])], $t['cs']), fType($t['body'])];
    }
    throw new \RuntimeException('Bad type');
}
function fMeta(array $m): array {
    return $m['k'] === 'IsConstructor' ? ['IsConstructor', [$m['ct']], $m['ids']] : [$m['k']];
}
function fBid(array $b): array {
    return ['SourceBindingId', $b['modName'], $b['id']];
}
function fUsage(array $u): array {
    $id = static fn($x) => $x;
    return [
        'SourceUsage',
        fOpt(static fn($b) => ['BindingUsage', fBid($b['binding']), fOpt($id, $b['maxUses']), fOpt($id, $b['esc'])], $u['bu']),
        fOpt(static fn($v) => ['VariableUse', fBid($v['binding']), fOpt($id, $v['lastLocalUse'])], $u['vu']),
    ];
}
function fAnn(array $a): array {
    return ['Ann', fSpan($a['span']), fOpt('fMeta', $a['meta']), fOpt('fType', $a['type']), fOpt('fUsage', $a['usage'])];
}
function fQual(array $q): array {
    return ['Qualified', fOpt(static fn($x) => $x, $q['mod']), $q['id']];
}
function fLit(callable $f, array $l): array {
    switch ($l['k']) {
        case 'LitInt': case 'LitNumber': case 'LitString': case 'LitChar': case 'LitBoolean': return [$l['k'], $l['v']];
        case 'LitArray': return ['LitArray', array_map($f, $l['v'])];
        case 'LitRecord': return ['LitRecord', array_map(static fn($kv) => ['Prop', $kv[0], $f($kv[1])], $l['v'])];
    }
    throw new \RuntimeException('Bad lit');
}
function fBinder(array $b): array {
    switch ($b['k']) {
        case 'BinderNull': return ['BinderNull', fAnn($b['ann'])];
        case 'BinderVar': return ['BinderVar', fAnn($b['ann']), $b['id']];
        case 'BinderNamed': return ['BinderNamed', fAnn($b['ann']), $b['id'], fBinder($b['b'])];
        case 'BinderLit': return ['BinderLit', fAnn($b['ann']), fLit('fBinder', $b['lit'])];
        case 'BinderConstructor': return ['BinderConstructor', fAnn($b['ann']), fQual($b['ty']), fQual($b['ct']), array_map('fBinder', $b['bs'])];
    }
    throw new \RuntimeException('Bad binder');
}
function fExpr(array $e): array {
    switch ($e['k']) {
        case 'ExprVar': return ['ExprVar', fAnn($e['ann']), fQual($e['v'])];
        case 'ExprLit': return ['ExprLit', fAnn($e['ann']), fLit('fExpr', $e['lit'])];
        case 'ExprConstructor': return ['ExprConstructor', fAnn($e['ann']), $e['ty'], $e['ct'], $e['fs']];
        case 'ExprAccessor': return ['ExprAccessor', fAnn($e['ann']), fExpr($e['e']), $e['f']];
        case 'ExprUpdate': return ['ExprUpdate', fAnn($e['ann']), fExpr($e['e']), array_map(static fn($kv) => ['Prop', $kv[0], fExpr($kv[1])], $e['us'])];
        case 'ExprAbs': return ['ExprAbs', fAnn($e['ann']), $e['arg'], fExpr($e['body'])];
        case 'ExprApp': return ['ExprApp', fAnn($e['ann']), fExpr($e['fn']), fExpr($e['arg'])];
        case 'ExprCase':
            return ['ExprCase', fAnn($e['ann']), array_map('fExpr', $e['es']), array_map(static fn($a) => [
                'CaseAlternative',
                array_map('fBinder', $a['bs']),
                $a['g']['k'] === 'Unconditional'
                    ? ['Unconditional', fExpr($a['g']['e'])]
                    : ['Guarded', array_map(static fn($g) => ['Guard', fExpr($g['c']), fExpr($g['e'])], $a['g']['gs'])],
            ], $e['alts'])];
        case 'ExprLet': return ['ExprLet', fAnn($e['ann']), array_map('fBind', $e['bs']), fExpr($e['e'])];
        case 'ExprTypeApp': return ['ExprTypeApp', fAnn($e['ann']), fExpr($e['e']), fType($e['t'])];
    }
    throw new \RuntimeException('Bad expr');
}
function fBinding(array $b): array {
    return ['Binding', fAnn($b['ann']), $b['id'], fExpr($b['e'])];
}
function fBind(array $b): array {
    return $b['k'] === 'NonRec' ? ['NonRec', fBinding($b['b'])] : ['Rec', array_map('fBinding', $b['bs'])];
}
function fModule(array $m): array {
    return [
        'Module', $m['name'], $m['path'], fSpan($m['span']),
        array_map(static fn($i) => ['Import', fAnn($i['ann']), $i['mod']], $m['imports']),
        $m['exports'],
        array_map(static fn($r) => ['ReExport', $r['mod'], $r['id']], $m['reExports']),
        array_map(static fn($d) => ['DataDecl', $d['name'], $d['vars'], array_map(static fn($c) => ['DataConstructor', $c['name'], array_map('fType', $c['fields'])], $d['ctors'])], $m['dataDecls']),
        array_map(static fn($c) => ['ClassDecl', $c['name'], $c['vars'], array_map(static fn($s) => [$s[0], array_map('fType', $s[1])], $c['scs']), array_map(static fn($ms) => [$ms[0], fType($ms[1])], $c['ms'])], $m['classDecls']),
        array_map('fBind', $m['decls']),
        array_map(static fn($f) => [$f[0], fOpt('fType', $f[1])], $m['foreign']),
        array_map(static fn($c) => [$c['k'], $c['v']], $m['comments']),
    ];
}

$decodeFn = $mode === 'ffi' ? 'decodeModuleFP' : 'decodeModuleImp';
$decodeText = static fn(string $txt): array => $decodeFn(json_decode($txt));
$corpusPath = getenv('DIAG_CORPUS');
if ($corpusPath === false || $corpusPath === '') {
    throw new \RuntimeException('DIAG_CORPUS is required');
}
$files = json_decode(file_get_contents($corpusPath));
$texts = [];
$parsed = [];
$expectedJSON = [];
$expectedAST = [];
foreach ($files as $f) {
    $texts[] = $f->contents;
    $p = json_decode($f->contents);
    $parsed[] = $p;
    $expectedJSON[] = hashVal($p);
    $expectedAST[] = hashVal(fModule($decodeFn($p)));
}

$n = count($texts);
$sink = null;
$phases = [];
foreach (['parse', 'decode', 'combined'] as $phase) {
    $samples = [];
    for ($pass = 0; $pass < 7; $pass++) {
        $results = [];
        $start = hrtime(true);
        for ($i = 0; $i < $n; $i++) {
            if ($phase === 'parse') {
                $r = json_decode($texts[$i]);
            } elseif ($phase === 'decode') {
                $r = $decodeFn($parsed[$i]);
            } else {
                $r = $decodeText($texts[$i]);
            }
            $results[$i] = $r;
            $sink = $r;
        }
        $elapsed = (hrtime(true) - $start) / 1000.0;
        $fps = [];
        for ($i = 0; $i < $n; $i++) {
            $fps[] = hashVal($phase === 'parse' ? $results[$i] : fModule($results[$i]));
        }
        $exp = $phase === 'parse' ? $expectedJSON : $expectedAST;
        if ($fps !== $exp) {
            throw new \RuntimeException('Unstable ' . $phase);
        }
        unset($results);
        if ($pass >= 2) {
            $samples[] = ['time_us' => $elapsed];
        }
    }
    $minTime = min(array_column($samples, 'time_us'));
    $phases[$phase] = ['samples' => $samples, 'time_us' => $minTime];
}

echo json_encode([
    'backend' => 'php-' . $mode,
    'modules' => $n,
    'fingerprints' => $expectedAST,
    'json_fingerprints' => $expectedJSON,
    'phases' => $phases,
    'php' => PHP_VERSION,
]) . "\n";
