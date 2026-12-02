// Adapted from MHSanaei/3x-ui InboundFormModal.tsx @26737945 (GPL-3.0, see ../../LICENSE.3x-ui).
import './EditorTabs.css';

const labels = { basic: '基本设置', protocol: '协议', stream: '传输', security: '安全', advanced: '高级' };
export type EditorTab = keyof typeof labels;

export function tabForValidationPath(path: string): EditorTab {
  if (/security|reality|tls/i.test(path)) return 'security';
  if (/transport|stream|xhttp|sockopt/i.test(path)) return 'stream';
  if (/settings|protocol|client|binding/i.test(path)) return 'protocol';
  if (/raw_patch|outbound/i.test(path)) return 'advanced';
  return 'basic';
}

export function EditorTabs({activeTab, onChange, disabled, singBox}: {activeTab: EditorTab; onChange: (tab: EditorTab) => void; disabled: boolean; singBox: boolean}) {
  return <nav className="core-editor-tabs" aria-label="配置分区">
    {(Object.keys(labels) as EditorTab[]).filter(key => !singBox || (key !== 'stream' && key !== 'security')).map(key => <button type="button" key={key}
      aria-current={activeTab === key ? 'page' : undefined} disabled={disabled} onClick={() => onChange(key)}>{labels[key]}</button>)}
  </nav>;
}
