import type * as React from 'react';
type Node = React.ReactNode;
export type IconName = 'mail' | 'download' | 'print' | 'copy' | 'globe' | 'chevron-down' | 'arrow-right' | 'arrow-outward' | 'monitor' | 'sun' | 'moon' | 'menu' | 'close';
export interface ButtonProps extends React.ButtonHTMLAttributes<HTMLButtonElement> { variant?: 'primary' | 'ghost' | 'outline'; href?: string; icon?: IconName | Node; iconAfter?: 'arrow-outward'; iconOnly?: boolean; pressed?: boolean; target?: string; rel?: string }
export interface SkipLinkProps { href?: string; children?: Node }
export interface TextInputProps extends React.InputHTMLAttributes<HTMLInputElement> { label?: Node }
export interface NavLink { label: string; href: string; current?: boolean }
export type ThemeChoice = 'system' | 'light' | 'dark';
export interface NavBarProps { name: string; monogram?: string; homeHref?: string; links: NavLink[]; email?: string; theme?: ThemeChoice; onThemeChange?: (t: ThemeChoice) => void; menuOpen?: boolean }
export interface NavMobilePanelProps { links: NavLink[]; email?: string; theme?: ThemeChoice; onThemeChange?: (t: ThemeChoice) => void; onClose?: () => void }
export interface ThemeSwitchProps { value?: ThemeChoice; onChange?: (t: ThemeChoice) => void; name?: string }
export interface HeroProps { badges?: { label: string; status?: 'healthy' | 'warning' | 'error' }[]; headline: Node; headingLevel?: 'xxl' | 'xl'; subtitle?: Node; projectsHref?: string; projectsLabel?: string; email?: string; cvHref?: string; cvLabel?: string; socials?: { label: string; href: string; icon?: Node; short?: string }[] }
export interface SectionProps { id?: string; eyebrow?: Node; title?: Node; glow?: 'blue' | 'green' | 'orange' | 'red'; children?: Node }
export interface SectionEyebrowProps { as?: string; children?: Node }
export interface PostHeaderProps { blogHref?: string; type: string; title: Node; subtitle?: Node }
export interface ProjectCardProps { href: string; date?: string; title: Node; summary?: Node; stack?: string[]; readLabel?: string }
export interface Highlight { text: Node; project?: { href: string; label: string } }
export interface TimelineItemProps { dates: string; role: Node; company?: Node; highlights?: Highlight[] }
export interface TimelineProps { items?: TimelineItemProps[]; children?: Node }
export interface ArticleRowProps { href: string; title: Node; summary?: Node; type?: string; meta?: string[]; tags?: string[] }
export interface ArticleListProps { items?: ArticleRowProps[]; children?: Node }
export interface FaqItemProps { id?: string; question: Node; answer: Node; related?: { href: string; label: string }[]; open?: boolean }
export interface KeyValueItem { key: Node; value?: Node; href?: string; extra?: Node[]; badges?: string[] }
export interface KeyValueListProps { mode?: 'split' | 'stacked'; alignKeys?: 'right' | 'left'; items: KeyValueItem[] }
export interface PageRailProps { title?: Node; groups?: { heading?: Node; items?: KeyValueItem[]; content?: Node }[]; railExtra?: Node; sticky?: boolean; railAfter?: boolean; label?: string; children?: Node }
export interface AskAiProps { title?: Node; text?: Node; prompt: string; targets?: { label: string; href: string }[] }
export interface BadgeProps { status?: 'healthy' | 'warning' | 'error'; children?: Node }
export interface StatusDotProps { tone?: 'healthy' | 'warning' | 'error'; label?: string }
export type CodeSegment = string | ['kw' | 'fn' | 'str' | 'val' | 'com', string];
export interface CodeWindowProps { label?: string; code?: string | CodeSegment[]; tabs?: { label: string; code: string | CodeSegment[] }[] }
export interface InlineCodeProps { children?: Node }
export interface ProseProps { children?: Node }
export interface FooterLink { label: string; href: string; rel?: string; icon?: IconName }
export interface FooterProps { name: string; tagline?: Node; email?: string; pages?: FooterLink[]; profiles?: FooterLink[]; copyright: Node }
export interface IconProps { name: IconName; size?: 16 | 20; label?: string }
export declare function Button(p: ButtonProps): React.ReactElement;
export declare function SkipLink(p: SkipLinkProps): React.ReactElement;
export declare function TextInput(p: TextInputProps): React.ReactElement;
export declare function NavBar(p: NavBarProps): React.ReactElement;
export declare function NavMobilePanel(p: NavMobilePanelProps): React.ReactElement;
export declare function ThemeSwitch(p: ThemeSwitchProps): React.ReactElement;
export declare function Hero(p: HeroProps): React.ReactElement;
export declare function Section(p: SectionProps): React.ReactElement;
export declare function SectionEyebrow(p: SectionEyebrowProps): React.ReactElement;
export declare function PostHeader(p: PostHeaderProps): React.ReactElement;
export declare function ProjectCard(p: ProjectCardProps): React.ReactElement;
export declare function Timeline(p: TimelineProps): React.ReactElement;
export declare function TimelineItem(p: TimelineItemProps): React.ReactElement;
export declare function ArticleList(p: ArticleListProps): React.ReactElement;
export declare function ArticleRow(p: ArticleRowProps): React.ReactElement;
export declare function FaqItem(p: FaqItemProps): React.ReactElement;
export declare function KeyValueList(p: KeyValueListProps): React.ReactElement;
export declare function PageRail(p: PageRailProps): React.ReactElement;
export declare function AskAi(p: AskAiProps): React.ReactElement;
export declare function Badge(p: BadgeProps): React.ReactElement;
export declare function StatusDot(p: StatusDotProps): React.ReactElement;
export declare function CodeWindow(p: CodeWindowProps): React.ReactElement;
export declare function InlineCode(p: InlineCodeProps): React.ReactElement;
export declare function Prose(p: ProseProps): React.ReactElement;
export declare function Footer(p: FooterProps): React.ReactElement;
export declare function Icon(p: IconProps): React.ReactElement;
declare global { interface Window { Obsidian: { Button: typeof Button; SkipLink: typeof SkipLink; TextInput: typeof TextInput; NavBar: typeof NavBar; NavMobilePanel: typeof NavMobilePanel; ThemeSwitch: typeof ThemeSwitch; Hero: typeof Hero; Section: typeof Section; SectionEyebrow: typeof SectionEyebrow; PostHeader: typeof PostHeader; ProjectCard: typeof ProjectCard; Timeline: typeof Timeline; TimelineItem: typeof TimelineItem; ArticleList: typeof ArticleList; ArticleRow: typeof ArticleRow; FaqItem: typeof FaqItem; KeyValueList: typeof KeyValueList; PageRail: typeof PageRail; AskAi: typeof AskAi; Badge: typeof Badge; StatusDot: typeof StatusDot; CodeWindow: typeof CodeWindow; InlineCode: typeof InlineCode; Prose: typeof Prose; Footer: typeof Footer; Icon: typeof Icon } } }
