import { renderMarkdown } from './markdown';

describe('renderMarkdown', () => {
  it('escapes HTML and renders basic blocks', () => {
    const html = renderMarkdown('## Title\n\nHello <script>x</script> **bold** `a<b`\n\n- one\n- two\n\n```\nlet x = 1 < 2;\n```');
    expect(html).toContain('<h4>Title</h4>');
    expect(html).not.toContain('<script>');
    expect(html).toContain('&lt;script&gt;');
    expect(html).toContain('<strong>bold</strong>');
    expect(html).toContain('<code>a&lt;b</code>');
    expect(html).toContain('<ul><li>one</li><li>two</li></ul>');
    expect(html).toContain('<pre><code>let x = 1 &lt; 2;</code></pre>');
  });
});
