import { htmlToText } from './htmlToText';

describe('htmlToText', () => {
  it('keeps the text and drops markup and scripts', () => {
    const text = htmlToText('<p>Remote <b>code</b> execution<script>alert(1)</script></p>');
    expect(text).toContain('Remote code execution');
    expect(text).not.toContain('<');
  });

  it('leaves plain text alone', () => {
    expect(htmlToText('  plain text  ')).toBe('plain text');
  });
});
