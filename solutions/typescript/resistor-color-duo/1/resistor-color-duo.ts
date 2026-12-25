export class ResistorColor {
  private colors: string[];

  private colorsMapping: string[] = [
    'black',
    'brown',
    'red',
    'orange',
    'yellow',
    'green',
    'blue',
    'violet',
    'grey',
    'white'
  ];

  constructor(colors: string[]) {
    if (colors.length < 2) {
      throw new Error('At least two colors need to be present');
    }

    this.colors = colors;
  }

  value = (): number => {
    return Number(
      this.colors
        .map((val:string) => this.colorsMapping.indexOf(val))
        .join('')
        .slice(0, 2)
    )
  };
}
