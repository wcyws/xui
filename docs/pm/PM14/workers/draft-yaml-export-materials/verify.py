"""Independent full-value normal proof: ruamel pure YAML 1.2 -> int/Decimal."""
import argparse
import hashlib
import json
from decimal import Decimal
from pathlib import Path
from ruamel.yaml import YAML
from ruamel.yaml.nodes import MappingNode, ScalarNode, SequenceNode


def read_json(path):
    return json.loads(Path(path).read_text(), parse_int=int, parse_float=Decimal)


# Reused from the public #2243 interface parser; no Python float construction.
def yaml_value(node, counts):
    if isinstance(node, MappingNode):
        pairs = [(yaml_value(k, counts), yaml_value(v, counts)) for k, v in node.value]
        assert all(isinstance(k, str) for k, _ in pairs), 'non-string mapping key'
        assert len(dict(pairs)) == len(pairs), 'duplicate mapping key'
        assert not pairs or node.flow_style is False, 'nonempty mapping must be block'
        return dict(pairs)
    if isinstance(node, SequenceNode):
        assert not node.value or node.flow_style is False, 'nonempty sequence must be block'
        return [yaml_value(v, counts) for v in node.value]
    assert isinstance(node, ScalarNode)
    tag = node.tag.removeprefix('tag:yaml.org,2002:')
    counts[tag] = counts.get(tag, 0) + 1
    if tag == 'str':
        return node.value
    if tag == 'null':
        return None
    if tag == 'bool':
        assert node.value in ('true', 'false')
        return node.value == 'true'
    if tag == 'int':
        return int(node.value, 10)
    if tag == 'float':
        return Decimal(node.value)
    raise AssertionError(f'unexpected scalar tag {tag}')


def same(expected, actual, at='$'):
    numeric = lambda x: isinstance(x, (int, Decimal)) and not isinstance(x, bool)
    if numeric(expected) and numeric(actual):
        assert expected == actual, f'{at}: numeric value differs'
    elif isinstance(expected, dict):
        assert isinstance(actual, dict) and expected.keys() == actual.keys(), f'{at}: complete keys differ'
        for key in expected:
            same(expected[key], actual[key], at + '.' + key)
    elif isinstance(expected, list):
        assert isinstance(actual, list) and len(expected) == len(actual), f'{at}: list length differs'
        for i, value in enumerate(expected):
            same(value, actual[i], f'{at}[{i}]')
    else:
        assert type(expected) is type(actual) and expected == actual, f'{at}: type/value differs'


def row(snapshot, node_id):
    table = snapshot['tables']['node_drafts']
    found = [dict(zip(table['columns'], r)) for r in table['rows'] if r[table['columns'].index('node_id')] == node_id]
    assert len(found) == 1
    return found[0]


def main():
    p = argparse.ArgumentParser()
    for name in ('input', 'expected', 'root'):
        p.add_argument('--' + name, required=True)
    args = p.parse_args()
    root = Path(args.root)
    inp, expected = read_json(args.input), read_json(args.expected)
    assert set(expected) == {'node_id', 'expected_saved_version', 'created_at', 'initial_updated_at', 'last_applied_revision', 'document', 'unsaved_texts', 'unsaved_form', 'rules'}
    assert isinstance(inp['initial_draft_version'], str) and isinstance(expected['expected_saved_version'], str)
    assert int(expected['expected_saved_version']) == int(inp['initial_draft_version']) + 1
    assert expected['node_id'] == inp['node_id']
    same(inp['unsaved_texts'], expected['unsaved_texts'])
    same(inp['unsaved_form'], expected['unsaved_form'])
    assert set(inp['unsaved_texts']) == {'inbounds', 'outbounds', 'core', 'raw_patch'}
    assert all(isinstance(v, str) for v in expected['rules'].values())
    setup, saved = read_json(root / 'database-setup.json'), read_json(root / 'database-saved.json')
    initial, persisted = row(setup, expected['node_id']), row(saved, expected['node_id'])
    assert persisted['draft_version'] == int(expected['expected_saved_version'])
    assert persisted['created_at'] == expected['created_at'] == inp['initial_created_at']
    assert persisted['last_applied_revision'] == expected['last_applied_revision'] == inp['initial_last_applied_revision']
    assert initial['updated_at'] == expected['initial_updated_at'] == inp['initial_updated_at']
    assert persisted['updated_at'] != expected['initial_updated_at']
    same(expected['document'], json.loads(persisted['document'], parse_int=int, parse_float=Decimal), '$.saved.document')
    # The only permitted write interval is the explicit Save, with three columns.
    same(setup['schema'], saved['schema'], '$.schema')
    assert setup['tables'].keys() == saved['tables'].keys()
    for name, table in setup['tables'].items():
        if name != 'node_drafts':
            same(table, saved['tables'][name], '$.save.tables.' + name)
        else:
            after = saved['tables'][name]
            same(table['columns'], after['columns'])
            assert len(table['rows']) == len(after['rows'])
            for before_row in table['rows']:
                original = dict(zip(table['columns'], before_row))
                got = row(saved, original['node_id'])
                for key, value in original.items():
                    if original['node_id'] != expected['node_id'] or key not in {'document', 'draft_version', 'updated_at'}:
                        same(value, got[key], '$.save.' + key)
    full = {'node_id': persisted['node_id'], 'draft_version': persisted['draft_version'], 'document': expected['document'], 'created_at': persisted['created_at'], 'updated_at': persisted['updated_at'], 'last_applied_revision': persisted['last_applied_revision']}
    attachments = []
    for label in ('first', 'reopened'):
        for fmt in ('json', 'yaml'):
            prefix = label + '-' + fmt
            path = root / prefix / ('xui-node-draft.' + fmt)
            body = path.read_bytes()
            assert body == (root / (prefix + '.http-body')).read_bytes(), prefix + ': original HTTP bytes differ'
            counts = {}
            if fmt == 'json':
                actual = json.loads(body, parse_int=int, parse_float=Decimal)
            else:
                parser = YAML(typ='rt', pure=True)
                parser.version = (1, 2)
                nodes = list(parser.compose_all(body.decode('utf-8')))
                assert len(nodes) == 1, 'one UTF-8 YAML document'
                actual = yaml_value(nodes[0], counts)
            same(full, actual, '$.' + prefix)
            before = read_json(root / ('database-' + prefix + '-before.json'))
            after = read_json(root / ('database-' + prefix + '-after.json'))
            same(before, after, '$.' + prefix + '.whole_state')
            same(saved, before, '$.' + prefix + '.saved_state')
            state_before = read_json(root / (prefix + '-before-ui.json'))
            state_after = read_json(root / (prefix + '-after-ui.json'))
            same(state_before, state_after, '$.' + prefix + '.ui')
            if label == 'first':
                same(expected['unsaved_texts'], state_before['texts'])
                assert state_before['form']['open'] is True
                assert state_before['form']['tag'] == expected['unsaved_form']['tag']
                assert state_before['form']['inbound_id'] == expected['unsaved_form']['inbound_id']
            else:
                for group, text in state_before['texts'].items():
                    same(expected['document'][group], json.loads(text, parse_int=int, parse_float=Decimal))
                assert state_before['form']['open'] is False
                assert body == (root / ('first-' + fmt) / ('xui-node-draft.' + fmt)).read_bytes()
            receipt = read_json(root / (prefix + '-download.json'))
            assert receipt['filename'] == 'xui-node-draft.' + fmt
            assert receipt['headers']['content-type'] == ('application/yaml' if fmt == 'yaml' else 'application/json; charset=utf-8')
            assert receipt['headers']['content-disposition'] == 'attachment; filename=xui-node-draft.' + fmt
            assert receipt['headers']['cache-control'] == 'no-store'
            assert receipt['headers']['x-request-id']
            assert int(receipt['headers']['content-length']) == len(body)
            attachments.append({'phase': prefix, 'bytes': len(body), 'sha256': hashlib.sha256(body).hexdigest(), 'scalar_counts': counts})
        same(saved, read_json(root / ('database-' + label + '-stopped.json')), '$.' + label + '.stopped_state')
        requests = read_json(root / (label + '-native-http.json'))
        assert sum(r['method'] == 'PATCH' for r in requests) == (1 if label == 'first' else 0)
        assert all(r['method'] == 'GET' or r['method'] == 'PATCH' and r['url'].endswith('/draft') for r in requests)
    processes = read_json(root / 'processes.json')
    assert len(processes) == 4 and len({p['pid'] for p in processes}) == 4
    assert all(p['uid'] == 1002 and p['namespace'] == read_json(root / 'network-isolation.json')['namespace'] and p['exited'] and (p['exit_code'] == 0 or p['exit_signal'] == 'SIGTERM') for p in processes)
    assert processes[1]['profile'] != processes[3]['profile']
    report = {'result': 'PASS', 'full_six_fields_typed_raw': True, 'exact_saved_version': str(persisted['draft_version']), 'four_texts_and_unsubmitted_basic_form': True, 'whole_schema_tables_rows_blobs_zero_write_per_download': True, 'same_db_key_new_pids_profiles': True, 'attachments': attachments, 'parser': 'ruamel pure YAML1.2 compose to int/Decimal; no float construction', 'limits': 'Worker public proof only; PM independent acceptance pending. No Compile/Push/Node/Core/SSH/VM/NAS.'}
    (root / 'verification.json').write_text(json.dumps(report, ensure_ascii=False, indent=2) + '\n')
    print(json.dumps(report, ensure_ascii=False))


if __name__ == '__main__':
    main()
