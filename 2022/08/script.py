

def getCount(list):
    count = 0
    
    return count

if __name__ == "__main__":
    with open('input.txt') as f:        
        lines = [s.strip() for s in f.readlines()]
    answer = getCount(lines)
    print(answer)
    with open('output.txt', 'w') as outfile:
        outfile.write(str(answer))