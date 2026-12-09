import { themeRoles } from '@/data/reference';
import { themes } from '@/data/themes';
import styles from './docs.module.css';
import { ThemeGallery } from './theme-gallery';

export function SectionsCustomize() {
  return (
    <>
      <h2 id="config">Configuration</h2>
      <p>
        grove reads <code>$XDG_CONFIG_HOME/grove/config.toml</code>, or{' '}
        <code>~/.config/grove/config.toml</code>. Without a file it uses the defaults. Flags win
        over the file, and the file wins over defaults.
      </p>
      <pre>
        <span className={styles.comment}># grove settings. Delete a line to use its default.</span>
        {'\n\n'}
        <span className={styles.comment}>
          # Color theme. "grove themes" lists them. The --theme flag overrides it.
        </span>
        <span className={styles.comment}>
          # Use "auto" to follow the terminal's light or dark background.
        </span>
        {'\ntheme = "branch"\n\n'}
        <span className={styles.comment}>
          # Themes "auto" picks for a dark and a light terminal.
        </span>
        {'\n'}
        <span className={styles.comment}># theme_dark = "branch"</span>
        {'\n'}
        <span className={styles.comment}># theme_light = "catppuccin-latte"</span>
        {'\n\n'}
        <span className={styles.comment}># Picker key bindings. Allowed: "default", "vim".</span>
        {'\nkeymap = "default"\n\n'}
        <span className={styles.comment}>
          # Show sessions whose directory is gone. The --all flag overrides it.
        </span>
        {'\nshow_gone = false\n\n'}
        <span className={styles.comment}># Group the picker by project. Toggle with ctrl+g.</span>
        {'\ngroup_by_repo = false'}
      </pre>
      <p>
        Saving from the settings popup rewrites only the changed lines, keeps your comments, and
        creates the file if needed. An unknown key or invalid value exits with code 2 and names the
        key and its allowed values.
      </p>

      <h2 id="themes">Themes</h2>
      <p>
        {themes.length} built-in themes. Set <code>theme</code> in the config or pass{' '}
        <code>--theme NAME</code>. Every theme keeps text, muted, accent and match at 4.5:1 contrast
        or more. Each one is tagged dark or light. You can try them on the{' '}
        <a href="/">landing page</a>, where the picker demo has a theme switcher.
      </p>
      <p>
        <code>grove themes</code> opens a chooser under your prompt. Type to filter, or type{' '}
        <code>light</code> or <code>dark</code> to narrow to that variant. Move with the arrow keys
        or <code>Ctrl-n</code> and <code>Ctrl-p</code> (<code>j</code> and <code>k</code> with the
        vim keymap), and watch a sample of grove change colors. Enter saves it as your default,
        comments kept; Esc leaves everything as it was. Exit code 0 after saving or cancelling, 1 if
        the config can’t be written, 2 for a bad name or config.
      </p>
      <p>
        <code>grove themes NAME</code> sets the default directly. Piped, <code>grove themes</code>{' '}
        prints the plain list with color samples, so scripts keep working.{' '}
        <code>grove settings</code> does the same for the whole settings popup, and prints{' '}
        <code>key = value</code> lines when piped.
      </p>
      <p>
        Set <code>theme = "auto"</code> (or pass <code>--theme auto</code>) and grove follows your
        terminal. On a light background it uses <code>theme_light</code>, default{' '}
        <code>catppuccin-latte</code>. On a dark one it uses <code>theme_dark</code>, default{' '}
        <code>branch</code>. Both keys take any built-in or custom theme. <code>auto</code> comes
        first in <code>grove themes</code> and in the settings popup, and the preview shows the
        theme it picks. If grove can’t read the background, such as when output is piped, it uses{' '}
        <code>theme_dark</code>.
      </p>
      <ThemeGallery themes={themes} />

      <h3 id="custom-themes">Custom themes</h3>
      <pre>
        {'theme = "midnight"\n\n[themes.midnight]\nbase = "nord"        '}
        <span className={styles.comment}># built-in to inherit from, default "branch"</span>
        {'\naccent = "#FF8800"\nselection = "#2B3A55"'}
      </pre>
      <p>
        Roles, each a <code>#RRGGBB</code> color:
      </p>
      <ul className={styles.chips}>
        {themeRoles.map((r) => (
          <li key={r}>
            <code>{r}</code>
          </li>
        ))}
      </ul>
      <p>
        A custom theme inherits <code>variant</code> (<code>dark</code> or <code>light</code>) from
        its base. Set <code>variant</code> in the table to change it. A custom theme named like a
        built-in replaces it, with a warning on stderr.
      </p>

      <h3 id="add-a-theme">Add a theme</h3>
      <p>
        Want your favorite palette built in? Each theme is one file,{' '}
        <code>themes/&lt;name&gt;.toml</code>, with a <code>source</code> link to the upstream
        palette, a <code>variant</code> of <code>dark</code> or <code>light</code> and every role
        above. No Go code. The tests check every file for valid colors and 4.5:1 contrast, so{' '}
        <code>make test</code> tells you when it&apos;s ready. Steps are in{' '}
        <a href="https://github.com/helderberto/grove/blob/main/CONTRIBUTING.md#adding-a-theme">
          Adding a theme
        </a>
        .
      </p>
    </>
  );
}
