use std::{
    collections::BTreeMap,
    env,
    fs::{self, File},
    io::{self, Read},
    path::{Path, PathBuf},
    time::Instant,
};

fn identical(a: &Path, b: &Path) -> io::Result<bool> {
    let (mut x, mut y) = (File::open(a)?, File::open(b)?);
    let (mut l, mut r) = ([0u8; 32768], [0u8; 32768]);
    let mut left = x.metadata()?.len();
    if left != y.metadata()?.len() {
        return Ok(false);
    }
    while left > 0 {
        let n = left.min(l.len() as u64) as usize;
        x.read_exact(&mut l[..n])?;
        y.read_exact(&mut r[..n])?;
        if l[..n] != r[..n] {
            return Ok(false);
        }
        left -= n as u64;
    }
    Ok(true)
}

fn scan(root: &Path) -> io::Result<Vec<(u64, Vec<PathBuf>)>> {
    let mut candidates: BTreeMap<u64, Vec<PathBuf>> = BTreeMap::new();
    if !fs::symlink_metadata(root)?.is_dir() {
        return Err(io::Error::new(
            io::ErrorKind::InvalidInput,
            "choose a real directory",
        ));
    }
    let mut dirs = vec![root.to_path_buf()];
    while let Some(dir) = dirs.pop() {
        for entry in fs::read_dir(dir)? {
            let item = entry?;
            let kind = item.file_type()?;
            if kind.is_dir() {
                dirs.push(item.path())
            } else if kind.is_file() {
                candidates
                    .entry(item.metadata()?.len())
                    .or_default()
                    .push(item.path())
            }
        }
    }
    let mut result = vec![];
    for (size, mut paths) in candidates {
        if paths.len() < 2 {
            continue;
        }
        paths.sort();
        let mut groups: Vec<Vec<PathBuf>> = vec![];
        'next: for path in paths {
            for group in &mut groups {
                if identical(&group[0], &path)? {
                    group.push(path);
                    continue 'next;
                }
            }
            groups.push(vec![path])
        }
        for group in groups {
            if group.len() > 1 {
                result.push((size, group))
            }
        }
    }
    Ok(result)
}

fn fixture(n: usize) -> io::Result<PathBuf> {
    let dir = env::temp_dir().join(format!(
        "filetwin-{}-{}",
        std::process::id(),
        std::time::SystemTime::now()
            .duration_since(std::time::UNIX_EPOCH)
            .unwrap()
            .as_nanos()
    ));
    fs::create_dir(&dir)?;
    for i in 0..n {
        fs::write(dir.join(i.to_string()), vec![(i / 2) as u8; 4096 + i / 2])?
    }
    Ok(dir)
}

fn main() -> io::Result<()> {
    let args: Vec<_> = env::args_os().collect();
    if args.len() != 2 {
        eprintln!("usage: filetwin DIRECTORY | --bench");
        std::process::exit(2)
    }
    if args[1] == "--bench" {
        let d = fixture(200)?;
        for _ in 0..5 {
            let start = Instant::now();
            let found = scan(&d)?;
            assert_eq!(found.len(), 100);
            println!(
                "200 files, 100 groups, {:.2} ms",
                start.elapsed().as_secs_f64() * 1000.0
            )
        }
        for i in 0..200 {
            fs::remove_file(d.join(i.to_string()))?
        }
        return fs::remove_dir(d);
    }
    let groups = scan(Path::new(&args[1]))?;
    let mut bytes: u128 = 0;
    for (size, files) in &groups {
        bytes += *size as u128 * (files.len() - 1) as u128;
        println!("{} files of {} bytes", files.len(), size);
        for file in files {
            println!("  {:?}", file)
        }
    }
    println!(
        "{} duplicate groups, {} logical duplicate bytes",
        groups.len(),
        bytes
    );
    Ok(())
}

#[cfg(test)]
mod tests {
    use super::*;
    #[test]
    fn groups() {
        let d = fixture(4).unwrap();
        let v = scan(&d).unwrap();
        assert_eq!(v.len(), 2);
        for i in 0..4 {
            fs::remove_file(d.join(i.to_string())).unwrap()
        }
        fs::remove_dir(d).unwrap()
    }
    #[test]
    fn same_size_different_tail() {
        let d = fixture(0).unwrap();
        let a = d.join("a");
        let b = d.join("b");
        let mut data = vec![0u8; 66000];
        fs::write(&a, &data).unwrap();
        data[65999] = 1;
        fs::write(&b, data).unwrap();
        assert!(scan(&d).unwrap().is_empty());
        fs::remove_file(a).unwrap();
        fs::remove_file(b).unwrap();
        fs::remove_dir(d).unwrap()
    }
    #[test]
    fn empty_files() {
        let d = fixture(0).unwrap();
        for name in ["a", "b"] {
            fs::write(d.join(name), []).unwrap()
        }
        assert_eq!(scan(&d).unwrap()[0].0, 0);
        for name in ["a", "b"] {
            fs::remove_file(d.join(name)).unwrap()
        }
        fs::remove_dir(d).unwrap()
    }
}
